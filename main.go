package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/ahmdyaasiin/bulkyhub-server/handler"
	"github.com/ahmdyaasiin/bulkyhub-server/pkg/database"
	"github.com/ahmdyaasiin/bulkyhub-server/pkg/http"
	querybuilder "github.com/ahmdyaasiin/bulkyhub-server/pkg/query_builder"
	"github.com/ahmdyaasiin/bulkyhub-server/pkg/storage"
	"github.com/ahmdyaasiin/bulkyhub-server/pkg/token"
	"github.com/ahmdyaasiin/bulkyhub-server/pkg/transactor"
	"github.com/ahmdyaasiin/bulkyhub-server/repository"
	"github.com/ahmdyaasiin/bulkyhub-server/usecase"
	"github.com/alecthomas/kingpin"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog/log"
)

type app struct {
	db database.IDB
}

func main() {
	err := godotenv.Load()
	if err != nil {
		panic(err)
	}

	http := http.NewFiber()

	port, err := strconv.Atoi(os.Getenv("POSTGRES_PORT"))
	if err != nil {
		panic(err)
	}

	database := database.NewPostgres(os.Getenv("POSTGRES_HOST"), os.Getenv("POSTGRES_USERNAME"), os.Getenv("POSTGRES_PASSWORD"), os.Getenv("POSTGRES_DATABASE"), os.Getenv("POSTGRES_SSL"), port)
	storage := storage.New(os.Getenv("MINIO_ENDPOINT"), os.Getenv("MINIO_REGION"), os.Getenv("MINIO_ACCESS_KEY"), os.Getenv("MINIO_SECRET_KEY"), os.Getenv("MINIO_SIGNATURE_HOST"), os.Getenv("MINIO_BUCKET_NAME"), os.Getenv("MINIO_PUBLIC_DOMAIN"))

	tx := transactor.New(database.GetConnection())
	jwt := token.New("bulkyhub", os.Getenv("JWT_SECRET"), 10)

	app := app{
		db: database,
	}

	if err := app.handleFlags(); err != nil {
		panic(err)
	}

	qdb := querybuilder.New()

	//repository
	repository := repository.New(qdb)

	//usecase
	usecase := usecase.New(storage, tx, jwt, repository)

	//routes
	handler := handler.New(usecase)

	file := http.Group("/files")
	file.Post("", handler.CreateFile)

	service_area := http.Group("/service_areas")
	service_area.Get("", handler.GetAllServiceArea)

	schedule_slot := http.Group("/schedule_slots")
	schedule_slot.Get("", handler.GetAllPickupScheduleSlots)
	schedule_slot.Get("/get-or-create", handler.GetOrCreatePickupSchedule)

	pickup_request := http.Group("/pickup_requests")
	pickup_request.Put("/:booking_code/items/:item_id", handler.PutPickupItem)
	pickup_request.Post("/:booking_code/items", handler.AddPickupItem)
	pickup_request.Get("/:booking_code", handler.GetPickupRequest)
	pickup_request.Post("", handler.CreatePickupRequest)
	pickup_request.Get("", handler.GetAllPickupRequests)
	pickup_request.Delete("/:booking_code/items/:item_id", handler.DeletePickupItem)
	pickup_request.Patch("/:booking_code", handler.UpdatePickupRequest)

	waste_type := http.Group("/waste_types")
	waste_type.Get("", handler.GetAllWasteType)

	admin := http.Group("/admin")
	admin.Post("/auth", handler.LoginAdmin)

	truck := http.Group("/trucks")
	truck.Post("/auth", handler.LoginTruck)
	truck.Post("", handler.CreateTruck)
	truck.Put("/:truck_id", handler.UpdateTruck)
	truck.Get("/:truck_id", handler.GetTruck)
	truck.Get("", handler.GetAllTruck)
	truck.Delete("/:truck_id", handler.DeleteTruck)

	http.Listen(":8001")
}

func (app *app) handleFlags() error {
	kingpin.UsageTemplate(kingpin.CompactUsageTemplate)

	m := kingpin.Flag("migrate", "Run database migration. (up|down|fresh)").
		Enum("up", "down", "fresh")
	s := kingpin.Flag("seed", "Run database seeder to add sample data.").Bool()
	f := kingpin.Flag("force", "Force run for migrate and/or seed").Short('f').Bool()

	kingpin.Parse()

	migrate := *m
	seed := *s
	needsConfirm := (slices.Contains([]string{"prod", "production"}, "dev")) && !*f

	if (slices.Contains([]string{"down", "fresh"}, migrate) || seed) && needsConfirm {
		fmt.Print("Are you sure you want to apply to production? [y/N] ")
		var response string
		_, _ = fmt.Scanln(&response)
		response = strings.ToLower(strings.TrimSpace(response))

		if response != "y" {
			var prefix string

			if migrate != "" {
				prefix += "[MIGRATE]"
			}

			if seed {
				prefix += "[SEEDER]"
			}

			log.Info().
				Msgf("%s Cancelled. No changes applied", prefix)

			os.Exit(0)
		}
	}

	if migrate != "" {
		if err := app.db.Migrate(migrate); err != nil {
			return err
		}

		if !seed || migrate == "down" {
			os.Exit(0)
		}
	}

	if seed {
		app.db.Seed()

		os.Exit(0)
	}

	return nil
}
