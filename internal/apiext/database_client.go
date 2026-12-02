package apiext

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/hashicorp/terraform-plugin-log/tflog"
	mittwaldv2 "github.com/mittwald/api-client-go/mittwaldv2/generated/clients"
	"github.com/mittwald/api-client-go/mittwaldv2/generated/clients/databaseclientv2"
	"github.com/mittwald/api-client-go/mittwaldv2/generated/schemas/databasev2"
	"github.com/mittwald/terraform-provider-mittwald/internal/apiutils"
)

type DatabaseClient interface {
	databaseclientv2.Client

	WaitUntilMysqlDatabaseIsReady(ctx context.Context, databaseID string, version string) error
	WaitUntilRedisDatabaseIsReady(ctx context.Context, databaseID string, version string) error
}

type databaseClient struct {
	databaseclientv2.Client
}

func NewDatabaseClient(c mittwaldv2.Client) DatabaseClient {
	return &databaseClient{
		Client: c.Database(),
	}
}

var databaseReadyPollOpts = apiutils.PollOpts{
	InitialDelay: 1 * time.Second,
	MaxDelay:     10 * time.Second,
}

// checkDatabaseReady determines whether a database has settled after a
// (potentially asynchronous) change. A database is considered ready once its
// status is "ready" and it reports the expected version; during an in-place
// version upgrade, the database transitions through intermediate states such
// as "migrating". If version is empty, the version check is skipped.
func checkDatabaseReady(ctx context.Context, databaseID string, status databasev2.DatabaseStatus, actualVersion, expectedVersion string) error {
	if status == databasev2.DatabaseStatusError {
		return fmt.Errorf("database %s is in error state", databaseID)
	}

	if status != databasev2.DatabaseStatusReady || (expectedVersion != "" && actualVersion != expectedVersion) {
		tflog.Debug(ctx, "database not ready yet", map[string]any{
			"database_id":      databaseID,
			"status":           string(status),
			"version":          actualVersion,
			"expected_version": expectedVersion,
		})
		return apiutils.ErrPollShouldRetry
	}

	return nil
}

// WaitUntilMysqlDatabaseIsReady waits until the given MySQL database is in the
// "ready" state and runs the given version.
func (c *databaseClient) WaitUntilMysqlDatabaseIsReady(ctx context.Context, databaseID string, version string) error {
	runner := func(ctx context.Context, req databaseclientv2.GetMysqlDatabaseRequest, reqEditors ...func(req *http.Request) error) (*databasev2.MySqlDatabase, *http.Response, error) {
		database, resp, err := c.GetMysqlDatabase(ctx, req, reqEditors...)
		if err != nil {
			return nil, nil, err
		}

		if err := checkDatabaseReady(ctx, databaseID, database.Status, database.Version, version); err != nil {
			return nil, nil, err
		}

		return database, resp, nil
	}

	_, err := apiutils.PollRequest(ctx, databaseReadyPollOpts, runner, databaseclientv2.GetMysqlDatabaseRequest{MysqlDatabaseID: databaseID})
	return err
}

// WaitUntilRedisDatabaseIsReady waits until the given Redis database is in the
// "ready" state and runs the given version.
func (c *databaseClient) WaitUntilRedisDatabaseIsReady(ctx context.Context, databaseID string, version string) error {
	runner := func(ctx context.Context, req databaseclientv2.GetRedisDatabaseRequest, reqEditors ...func(req *http.Request) error) (*databasev2.RedisDatabase, *http.Response, error) {
		database, resp, err := c.GetRedisDatabase(ctx, req, reqEditors...)
		if err != nil {
			return nil, nil, err
		}

		if err := checkDatabaseReady(ctx, databaseID, database.Status, database.Version, version); err != nil {
			return nil, nil, err
		}

		return database, resp, nil
	}

	_, err := apiutils.PollRequest(ctx, databaseReadyPollOpts, runner, databaseclientv2.GetRedisDatabaseRequest{RedisDatabaseID: databaseID})
	return err
}
