package seeders

import (
	"context"
	"fmt"

	"go.laravel.com/db"
)

func betaDemo(ctx context.Context) error {
	testers, err := db.Select[int64](ctx, `SELECT bt.user_id FROM beta_testers bt WHERE bt.is_active=1 AND bt.expires_at>NOW()`)
	if err != nil {
		return err
	}
	sector, err := db.SelectOne[int64](ctx, `SELECT id FROM activity_sectors WHERE is_test=1 AND is_active=1 ORDER BY id LIMIT 1`)
	if err != nil {
		return err
	}
	types, err := db.Select[int64](ctx, `SELECT id FROM activity_types WHERE is_test=1 AND is_active=1 ORDER BY id LIMIT 3`)
	if err != nil {
		return err
	}
	if len(types) == 0 {
		return fmt.Errorf("no hay tipos de actividad ficticios")
	}
	for _, userID := range testers {
		count, err := db.SelectOne[int64](ctx, `SELECT COUNT(*) FROM activities WHERE user_id=? AND is_test=1`, userID)
		if err != nil {
			return err
		}
		if count > 0 {
			continue
		}
		for i := 0; i < 3; i++ {
			typeID := types[i%len(types)]
			_, err = db.Exec(ctx, `INSERT INTO activities(user_id,is_test,sector_id,activity_type_id,activity_at,status,municipality,place,street,street_number,neighborhood,description,attendees,latitude,longitude,location_source,location_accuracy_m,created_at,updated_at) VALUES(?,1,?,?,DATE_SUB(UTC_TIMESTAMP(6),INTERVAL ? DAY),'realizada','Morelia',?,?,?,'Centro','Actividad ficticia para evaluación de la aplicación.',25,19.7026,-101.1922,'gps',8,UTC_TIMESTAMP(6),UTC_TIMESTAMP(6))`, userID, sector, typeID, i, "Avenida de prueba", fmt.Sprintf("%d", 100+i))
			if err != nil {
				return err
			}
		}
	}
	return nil
}
