package repository

import (
	"context"
	"fmt"
	"strings"

	migrate "github.com/rubenv/sql-migrate"
	"github.com/runsystemid/golog"
)

type DatabaseMigration struct {
	DB Sqlx `inject:"database"`
}

func (d *DatabaseMigration) Startup() error {
	ctx := context.Background()
	migrate.SetSchema("main")
	migRecords, err := migrate.GetMigrationRecords(d.DB.GetDB().DB, "postgres")
	if err != nil {
		golog.Error(ctx, "GET MIGRATION RECORDS ERROR", err)
		return err
	}

	mig := []*migrate.Migration{}
	for _, migRecord := range migRecords {
		if !strings.HasPrefix(migRecord.Id, "IGRI") {
			mig = append(mig, &migrate.Migration{Id: migRecord.Id})
		}
	}

	// Add migration here

	migSource := &migrate.MemoryMigrationSource{
		Migrations: mig,
	}

	res, err := migrate.Exec(d.DB.GetDB().DB, "postgres", migSource, migrate.Up)
	if err != nil {
		golog.Error(ctx, "MIGRATION ERROR", err)
		if res > 0 {
			rn, err := migrate.ExecMax(d.DB.GetDB().DB, "postgres", migSource, migrate.Down, res)
			if err != nil {
				golog.Error(ctx, "ROLLBACK FAILED", err)
				return err
			}
			golog.Info(ctx, fmt.Sprintf("Rolled back %d migrations.\n", rn))
			return err
		} else {
			golog.Info(ctx, "No rollback required.\n")
			return err
		}
	}

	if res > 0 {
		golog.Info(ctx, fmt.Sprintf("success applied %d migrations", res))
	} else {
		golog.Info(ctx, "no applied migration database")
	}

	return nil
}

func (d *DatabaseMigration) Shutdown() error {
	return nil
}
