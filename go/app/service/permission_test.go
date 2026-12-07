// app/service/permission_test.go

package service_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"iam-box/app/database"
	"iam-box/app/entities"
	errs "iam-box/app/errors"
	"iam-box/app/repository"
	"iam-box/app/service"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func newTestService(t *testing.T) *service.PermissionService {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "test.db")), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := database.Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	return service.NewPermissionService(
		*repository.NewPermissionRepository(db),
		*repository.NewDecisionRepository(db),
	)
}

func strptr(s string) *string { return &s }

func TestCheckWildcardAndSpecific(t *testing.T) {
	ctx := context.Background()
	svc := newTestService(t)

	// alice gets a wildcard grant for every invoice.
	created, err := svc.Grant(ctx, "alice", "delete", "invoice", nil)
	if err != nil {
		t.Fatalf("grant wildcard: %v", err)
	}
	if !created {
		t.Fatal("expected wildcard grant to create a row")
	}

	cases := []struct {
		name       string
		user       string
		action     string
		resourceID *string
		want       bool
	}{
		{"wildcard covers specific resource", "alice", "delete", strptr("123"), true},
		{"wildcard covers wildcard check", "alice", "delete", nil, true},
		{"different action denied", "alice", "update", strptr("123"), false},
		{"different user denied", "bob", "delete", strptr("123"), false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := svc.Check(ctx, tc.user, tc.action, "invoice", tc.resourceID)
			if err != nil {
				t.Fatalf("check: %v", err)
			}
			if got != tc.want {
				t.Fatalf("check = %v, want %v", got, tc.want)
			}
		})
	}

	// bob gets only a specific grant.
	if _, err := svc.Grant(ctx, "bob", "delete", "invoice", strptr("123")); err != nil {
		t.Fatalf("grant specific: %v", err)
	}

	if got, _ := svc.Check(ctx, "bob", "delete", "invoice", strptr("123")); !got {
		t.Fatal("bob should be allowed on invoice 123")
	}
	if got, _ := svc.Check(ctx, "bob", "delete", "invoice", strptr("456")); got {
		t.Fatal("bob should be denied on invoice 456")
	}
	if got, _ := svc.Check(ctx, "bob", "delete", "invoice", nil); got {
		t.Fatal("a specific grant must not cover the wildcard check")
	}
}

func TestGrantIsIdempotent(t *testing.T) {
	ctx := context.Background()
	svc := newTestService(t)

	created, err := svc.Grant(ctx, "alice", "delete", "invoice", strptr("123"))
	if err != nil || !created {
		t.Fatalf("first grant: created=%v err=%v", created, err)
	}

	created, err = svc.Grant(ctx, "alice", "delete", "invoice", strptr("123"))
	if err != nil {
		t.Fatalf("second grant: %v", err)
	}
	if created {
		t.Fatal("duplicate grant must not create a second row")
	}

	created, err = svc.Grant(ctx, "alice", "delete", "invoice", nil)
	if err != nil || !created {
		t.Fatalf("wildcard grant: created=%v err=%v", created, err)
	}

	created, err = svc.Grant(ctx, "alice", "delete", "invoice", strptr("999"))
	if err != nil {
		t.Fatalf("specific grant under wildcard: %v", err)
	}
	if created {
		t.Fatal("specific grant under an existing wildcard must be a no-op")
	}

	perms, err := svc.GetByUser(ctx, "alice", 100, 0)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(*perms) != 2 { // the specific 123 row and the wildcard
		t.Fatalf("got %d permissions, want 2", len(*perms))
	}
}

func TestUniqueIndexBlocksDuplicateInsert(t *testing.T) {
	ctx := context.Background()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "test.db")), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := database.Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	repo := repository.NewPermissionRepository(db)
	perm := &entities.Permission{UserID: "alice", Action: "delete", ResourceType: "invoice"}

	created, err := repo.Create(ctx, perm)
	if err != nil || !created {
		t.Fatalf("first create: created=%v err=%v", created, err)
	}

	created, err = repo.Create(ctx, &entities.Permission{UserID: "alice", Action: "delete", ResourceType: "invoice"})
	if err != nil {
		t.Fatalf("duplicate create returned an error instead of being a no-op: %v", err)
	}
	if created {
		t.Fatal("duplicate create must not insert a row")
	}
}

func TestRevokeWildcard(t *testing.T) {
	ctx := context.Background()
	svc := newTestService(t)

	if _, err := svc.Grant(ctx, "alice", "delete", "invoice", nil); err != nil {
		t.Fatalf("grant: %v", err)
	}

	if err := svc.Revoke(ctx, "alice", "delete", "invoice", nil); err != nil {
		t.Fatalf("revoke wildcard: %v", err)
	}

	if got, _ := svc.Check(ctx, "alice", "delete", "invoice", strptr("123")); got {
		t.Fatal("wildcard should be gone after revoke")
	}

	if err := svc.Revoke(ctx, "alice", "delete", "invoice", nil); !errors.Is(err, errs.ErrPermissionNotFound) {
		t.Fatalf("second revoke err = %v, want ErrPermissionNotFound", err)
	}
}

func TestCheckWritesAuditLog(t *testing.T) {
	ctx := context.Background()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "test.db")), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := database.Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	svc := service.NewPermissionService(
		*repository.NewPermissionRepository(db),
		*repository.NewDecisionRepository(db),
	)

	if _, err := svc.Check(ctx, "alice", "delete", "invoice", strptr("123")); err != nil {
		t.Fatalf("check: %v", err)
	}

	var count int64
	if err := db.Model(&entities.Decision{}).Count(&count).Error; err != nil {
		t.Fatalf("count decisions: %v", err)
	}
	if count != 1 {
		t.Fatalf("got %d audit rows, want 1", count)
	}
}
