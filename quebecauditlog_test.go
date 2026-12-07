package quebecauditlog_test

import (
	"slices"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"github.com/jeffersongoncalves/laravel-go-privacy"
	"github.com/jeffersongoncalves/laravel-go-quebec"
	"github.com/jeffersongoncalves/laravel-go-quebec-audit-log"
)

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func TestLogsColumnNamesAndDetectsTampering(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers: []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{
			quebec.New(func(cfg *privacy.Config) {
				cfg.Models = []privacy.Model{{Name: "Customer", Table: "customers", Fields: []privacy.Field{
					{Column: "name"}, {Column: "email", Anonymize: privacy.Hash},
				}}}
			}),
			quebecauditlog.New(),
		},
	}, laraveltest.Env(map[string]string{
		"APP_KEY":         "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
		"QUEBEC_HASH_KEY": "quebec-secret",
		"DATABASE_URL":    "sqlite::memory:",
	}), laraveltest.RefreshDatabase)
	ctx := client.Context()
	ana := privacy.NewSubject("Customer", 1)
	support := privacy.NewSubject("User", 7)

	viewed := must(quebecauditlog.Viewed(ctx, ana, "Support ticket #42"))
	viewed.Actor = &support
	log := must(quebecauditlog.Record(ctx, viewed))
	if log.Action != "viewed" || *log.Purpose != "Support ticket #42" || !slices.Equal(log.Columns.V, []string{"name", "email"}) {
		t.Errorf("log = %+v", log)
	}
	billing := must(quebecauditlog.Viewed(ctx, ana, "Billing", "email"))
	if !slices.Equal(billing.Columns, []string{"email"}) {
		t.Errorf("billing = %+v", billing)
	}

	if _, ok, err := quebecauditlog.Updated(ctx, ana, "updated_at"); ok || err != nil {
		t.Error("updated_at is not personal information")
	}
	entry, ok, err := quebecauditlog.Updated(ctx, ana, "email", "updated_at")
	if !ok || err != nil || !slices.Equal(entry.Columns, []string{"email"}) {
		t.Fatalf("updated = %+v %v %v", entry, ok, err)
	}
	must(quebecauditlog.Record(ctx, entry))
	must(quebecauditlog.Record(ctx, quebecauditlog.Deleted(ana)))
	if _, err := quebecauditlog.Viewed(ctx, privacy.NewSubject("Order", 1), "x"); err == nil {
		t.Error("Order is not declared")
	}

	if n := must(model.Query[privacy.AuditLog]().Count(ctx)); n != 3 {
		t.Errorf("entries = %d", n)
	}
	client.Command("quebec:audit-verify").AssertSuccessful()

	if _, err := db.Table("privacy_audit_logs").Where("id", "=", 2).Update(ctx, db.Values{"action": "viewed"}); err != nil {
		t.Fatal(err)
	}
	if broken := must(quebecauditlog.Verify(ctx)); broken != 2 {
		t.Errorf("broken = %d", broken)
	}
	client.Command("quebec:audit-verify").AssertFailed()
}
