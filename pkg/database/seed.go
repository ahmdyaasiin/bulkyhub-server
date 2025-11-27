package database

import (
	"github.com/ahmdyaasiin/bulkyhub-server/pkg/database/seeder"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
)

func (db *DB) Seed() {
	var successCount, errorCount int

	if len(seeder.WasteTypes) > 0 {
		queryInsertAdmin := `
			INSERT INTO waste_types (
				id,
				name
			) VALUES (
				:id,
				:name
			);
		`

		successCount = 0
		errorCount = 0

		for _, p := range seeder.WasteTypes {
			_, err := db.GetConnection().NamedExec(queryInsertAdmin, p)
			if err != nil {
				log.Error().
					Err(err).
					Str("waste_name", p.Name).
					Msg("[SEEDER][WASTE-TYPES] Failed to insert waste types")

				errorCount++
				continue
			}

			successCount++
		}

		log.Info().
			Int("success", successCount).
			Int("errors", errorCount).
			Msg("[SEEDER][WASTE-TYPES] Seeding completed")
	}

	if len(seeder.ServiceAreas) > 0 {
		queryInsertAdmin := `
			INSERT INTO service_areas (
				id,
				district,
				sub_district,
				community_number,
				is_active
			) VALUES (
				:id,
				:district,
				:sub_district,
				:community_number,
				:is_active
			);
		`

		successCount = 0
		errorCount = 0

		for _, p := range seeder.ServiceAreas {
			_, err := db.GetConnection().NamedExec(queryInsertAdmin, p)
			if err != nil {
				log.Error().
					Err(err).
					Str("area_district", p.District).
					Msg("[SEEDER][SERVICE-AREA] Failed to insert service area")

				errorCount++
				continue
			}

			successCount++
		}

		log.Info().
			Int("success", successCount).
			Int("errors", errorCount).
			Msg("[SEEDER][SERVICE-AREA] Seeding completed")
	}

	if len(seeder.Trucks) > 0 {
		queryInsertAdmin := `
			INSERT INTO trucks (
				id,
				name,
				email,
				password,
				plate_number,
				driver_name,
				status
			) VALUES (
				:id,
				:name,
				:email,
				:password,
				:plate_number,
				:driver_name,
				:status
			);
		`

		successCount = 0
		errorCount = 0

		for _, p := range seeder.Trucks {
			_, err := db.GetConnection().NamedExec(queryInsertAdmin, p)
			if err != nil {
				log.Error().
					Err(err).
					Str("truck_name", p.Name).
					Msg("[SEEDER][TRUCK] Failed to insert trucks")

				errorCount++
				continue
			}

			successCount++
		}

		log.Info().
			Int("success", successCount).
			Int("errors", errorCount).
			Msg("[SEEDER][TRUCK] Seeding completed")
	}

	if len(seeder.Admins) > 0 {
		queryInsertAdmin := `
			INSERT INTO admins (
				id,
				email,
				password
			) VALUES (
				:id,
				:email,
				:password
			);
		`

		successCount = 0
		errorCount = 0

		for _, p := range seeder.Admins {
			password, err := bcrypt.GenerateFromPassword([]byte(p.Password), 10)
			if err != nil {
				log.Error().
					Err(err).
					Str("admin_email", p.Email).
					Msg("[SEEDER][ADMIN] Failed to generate password")

				errorCount++
				continue
			}

			p.Password = string(password)

			_, err = db.GetConnection().NamedExec(queryInsertAdmin, p)
			if err != nil {
				log.Error().
					Err(err).
					Str("admin_email", p.Email).
					Msg("[SEEDER][ADMIN] Failed to insert admins")

				errorCount++
				continue
			}

			successCount++
		}

		log.Info().
			Int("success", successCount).
			Int("errors", errorCount).
			Msg("[SEEDER][ADMIN] Seeding completed")
	}
}
