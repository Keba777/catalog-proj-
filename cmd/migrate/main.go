package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	database "cloud.google.com/go/spanner/admin/database/apiv1"
	instance "cloud.google.com/go/spanner/admin/instance/apiv1"
	"google.golang.org/api/option"
	adminpb "google.golang.org/genproto/googleapis/spanner/admin/database/v1"
	instancepb "google.golang.org/genproto/googleapis/spanner/admin/instance/v1"
)

func main() {
	ctx := context.Background()
	if os.Getenv("SPANNER_EMULATOR_HOST") == "" {
		_ = os.Setenv("SPANNER_EMULATOR_HOST", "localhost:9010")
	}

	dsn := os.Getenv("SPANNER_DSN")
	if dsn == "" {
		dsn = "projects/local-project/instances/local-instance/databases/local-db"
	}

	parts := strings.Split(dsn, "/")
	projectID := parts[1]
	instanceID := parts[3]
	databaseID := parts[5]

	// 1. Create Instance
	instAdmin, err := instance.NewInstanceAdminClient(ctx, option.WithoutAuthentication())
	if err != nil {
		log.Fatal(err)
	}
	defer instAdmin.Close()

	_, err = instAdmin.CreateInstance(ctx, &instancepb.CreateInstanceRequest{
		Parent:     fmt.Sprintf("projects/%s", projectID),
		InstanceId: instanceID,
		Instance: &instancepb.Instance{
			Config:      fmt.Sprintf("projects/%s/instanceConfigs/emulator-config", projectID),
			DisplayName: instanceID,
			NodeCount:   1,
		},
	})
	if err != nil && !strings.Contains(err.Error(), "already exists") {
		log.Printf("Warning creating instance: %v", err)
	}

	// 2. Create Database
	dbAdmin, err := database.NewDatabaseAdminClient(ctx, option.WithoutAuthentication())
	if err != nil {
		log.Fatal(err)
	}
	defer dbAdmin.Close()

	schema, err := os.ReadFile("migrations/001_initial_schema.sql")
	if err != nil {
		log.Fatal(err)
	}

	// Filter out comments and empty lines from DDL
	var ddl []string
	for _, s := range strings.Split(string(schema), ";") {
		s = strings.TrimSpace(s)
		if s != "" {
			ddl = append(ddl, s)
		}
	}

	op, err := dbAdmin.CreateDatabase(ctx, &adminpb.CreateDatabaseRequest{
		Parent:          fmt.Sprintf("projects/%s/instances/%s", projectID, instanceID),
		CreateStatement: fmt.Sprintf("CREATE DATABASE `%s`", databaseID),
		ExtraStatements: ddl,
	})
	if err != nil {
		if strings.Contains(err.Error(), "already exists") {
			log.Printf("Database already exists. Dynamic migration not implemented.")
			return
		}
		log.Fatal(err)
	}

	if _, err := op.Wait(ctx); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Migration completed successfully.")
}
