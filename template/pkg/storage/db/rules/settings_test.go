package rules_test

import (
	"testing"

	"github.com/jackc/pgerrcode"

	"echo.go.dev/pkg/storage/db/dbtest"
)

// app_settings keeps its one seeded row (protect_app_settings,
// app_settings_pkey + its id check), and the site name isn't blank or
// padded (app_settings_site_name_not_blank).
func TestAppSettings(t *testing.T) {
	tx := dbtest.Tx(t)
	runRules(t, tx, nil, []ruleCase{
		{"edit", `update app_settings set site_name = 'Renamed', support_email = 'help@example.com'`, ""},
		{"blank site name", `update app_settings set site_name = ''`, pgerrcode.CheckViolation},
		{"padded site name", `update app_settings set site_name = ' Renamed'`, pgerrcode.CheckViolation},
		{"delete", `delete from app_settings`, pgerrcode.CheckViolation},
		{"truncate", `truncate app_settings`, pgerrcode.CheckViolation},
		{"second row", `insert into app_settings default values`, pgerrcode.UniqueViolation},
		{"another id", `insert into app_settings (id) values (2)`, pgerrcode.CheckViolation},
	})
}
