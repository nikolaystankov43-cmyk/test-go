package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"cloud.google.com/go/spanner/admin/database/apiv1"
	instanceadmin "cloud.google.com/go/spanner/admin/instance/apiv1"
	databasepb "google.golang.org/genproto/googleapis/spanner/admin/database/v1"
	instancepb "google.golang.org/genproto/googleapis/spanner/admin/instance/v1"
	"google.golang.org/api/option"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func main() {
	db := flag.String("db", "projects/test/instances/default/databases/product", "Spanner database path")
	dir := flag.String("migrations", "migrations", "Migrations directory containing .sql files")
	flag.Parse()

	project, instance, databaseID := parseDBPath(*db)
	if project == "" || instance == "" || databaseID == "" {
		log.Fatalf("invalid database path %q (expected projects/P/instances/I/databases/D)", *db)
	}

	ctx := context.Background()
	opts := []option.ClientOption{}
	if host := os.Getenv("SPANNER_EMULATOR_HOST"); host != "" {
		opts = append(opts, option.WithEndpoint(host))
	}

	instanceClient, err := instanceadmin.NewInstanceAdminClient(ctx, opts...)
	if err != nil {
		log.Fatalf("instance.NewInstanceAdminClient: %v", err)
	}
	defer instanceClient.Close()

	dbClient, err := database.NewDatabaseAdminClient(ctx, opts...)
	if err != nil {
		log.Fatalf("database.NewDatabaseAdminClient: %v", err)
	}
	defer dbClient.Close()

	_, _ = instanceClient.CreateInstance(ctx, &instancepb.CreateInstanceRequest{
		Parent:     "projects/" + project,
		InstanceId: instance,
		Instance: &instancepb.Instance{
			Config:      "regional-us-central1",
			DisplayName: "Emulator",
		},
	})

	allStatements := loadDDLStatements(*dir)
	if len(allStatements) == 0 {
		log.Println("No DDL statements found in", *dir)
		return
	}

	parent := fmt.Sprintf("projects/%s/instances/%s", project, instance)
	createOp, err := dbClient.CreateDatabase(ctx, &databasepb.CreateDatabaseRequest{
		Parent:          parent,
		CreateStatement: "CREATE DATABASE `" + databaseID + "`",
		ExtraStatements: allStatements,
	})
	if err != nil {
		if status.Code(err) == codes.AlreadyExists {
			ddlOp, uerr := dbClient.UpdateDatabaseDdl(ctx, &databasepb.UpdateDatabaseDdlRequest{
				Database:   *db,
				Statements: allStatements,
			})
			if uerr != nil {
				log.Fatalf("UpdateDatabaseDdl: %v", uerr)
			}
			ddlOp.Wait(ctx)
			fmt.Println("Migrations applied.")
			return
		}
		log.Fatalf("CreateDatabase: %v", err)
	}
	createOp.Wait(ctx)
	fmt.Println("Database created and migrations applied.")
}

func loadDDLStatements(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		log.Fatalf("read migrations dir: %v", err)
	}
	var allStatements []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			log.Fatalf("read %s: %v", path, err)
		}
		stmts := parseDDL(string(data))
		allStatements = append(allStatements, stmts...)
	}
	return allStatements
}

func parseDBPath(db string) (project, instance, databaseID string) {
	parts := strings.Split(db, "/")
	if len(parts) != 6 || parts[0] != "projects" || parts[2] != "instances" || parts[4] != "databases" {
		return "", "", ""
	}
	return parts[1], parts[3], parts[5]
}

func parseDDL(content string) []string {
	parts := strings.Split(content, ";")
	var out []string
	for _, p := range parts {
		s := strings.TrimSpace(p)
		if s == "" {
			continue
		}
		out = append(out, s)
	}
	return out
}
