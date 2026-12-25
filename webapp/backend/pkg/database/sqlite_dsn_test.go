package database

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestReadOnlySQLiteDSNOpensTheNamedFile(t *testing.T) {
	for _, name := range []string{"plain.db", "with space.db", "a#b.db", "a?b.db", "a%41b.db"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			seed := filepath.Join(dir, "seed")
			db, err := gorm.Open(sqlite.Open(seed), &gorm.Config{})
			require.NoError(t, err)
			require.NoError(t, db.Exec("CREATE TABLE marker (id INTEGER)").Error)
			sqlDB, err := db.DB()
			require.NoError(t, err)
			require.NoError(t, sqlDB.Close())
			path := filepath.Join(dir, name)
			require.NoError(t, os.Rename(seed, path))

			db, err = gorm.Open(sqlite.Open(readOnlySQLiteDSN(path)), &gorm.Config{})
			require.NoError(t, err)
			sqlDB, err = db.DB()
			require.NoError(t, err)
			defer sqlDB.Close()
			require.True(t, db.Migrator().HasTable("marker"))
			require.Error(t, db.Exec("CREATE TABLE other (id INTEGER)").Error, "read-only")
		})
	}
}
