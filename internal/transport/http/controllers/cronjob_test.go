package controllers

import (
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/nagare-agent/nagare/v2/internal/cronjob"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/mappers"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/services"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestCronJobController(t *testing.T) (*CronJobController, *cronjob.Manager, *repositories.SessionRepository) {
	t.Helper()

	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "main.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	manager := cronjob.NewCronJobManager(logger.NewLogger(), repositories.NewCronJobRepository(db), nil)
	service := services.NewCronJobService(manager, mappers.NewCronJobMapper())
	return NewCronJobController(service), manager, repositories.NewSessionRepository(db)
}

func TestCronJobController_List(t *testing.T) {
	controller, manager, sessions := newTestCronJobController(t)
	session := &domains.Session{Title: "Scheduled", Type: domains.UserSession}
	require.NoError(t, sessions.Create(t.Context(), session))
	_, err := manager.Create(t.Context(), session.ID, "Hourly", "Ping", "0 * * * *")
	require.NoError(t, err)

	app := fiber.New()
	app.Get("/cronjobs", controller.List)
	response, err := app.Test(httptest.NewRequest("GET", "/cronjobs?sessionId="+session.ID, nil))

	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, response.StatusCode)

	var payload struct {
		Data struct {
			CronJobs []struct {
				Name string `json:"name"`
			} `json:"cronjobs"`
		} `json:"data"`
	}
	require.NoError(t, json.NewDecoder(response.Body).Decode(&payload))
	require.Len(t, payload.Data.CronJobs, 1)
	assert.Equal(t, "Hourly", payload.Data.CronJobs[0].Name)
}

func TestCronJobController_UpdateStatus(t *testing.T) {
	controller, manager, sessions := newTestCronJobController(t)
	session := &domains.Session{Title: "Scheduled", Type: domains.UserSession}
	require.NoError(t, sessions.Create(t.Context(), session))
	created, err := manager.Create(t.Context(), session.ID, "Hourly", "Ping", "0 * * * *")
	require.NoError(t, err)

	app := fiber.New()
	app.Patch("/cronjobs/:id/status", controller.UpdateStatus)
	request := httptest.NewRequest("PATCH", "/cronjobs/"+created.ID+"/status", strings.NewReader(`{"is_active":false}`))
	request.Header.Set("Content-Type", "application/json")
	response, err := app.Test(request)

	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, response.StatusCode)

	var payload struct {
		Data struct {
			CronJob struct {
				Status string `json:"status"`
			} `json:"cronjob"`
		} `json:"data"`
	}
	require.NoError(t, json.NewDecoder(response.Body).Decode(&payload))
	assert.Equal(t, string(domains.CronJobStatusPaused), payload.Data.CronJob.Status)
}

func TestCronJobController_Delete(t *testing.T) {
	controller, manager, sessions := newTestCronJobController(t)
	session := &domains.Session{Title: "Scheduled", Type: domains.UserSession}
	require.NoError(t, sessions.Create(t.Context(), session))
	created, err := manager.Create(t.Context(), session.ID, "Hourly", "Ping", "0 * * * *")
	require.NoError(t, err)

	app := fiber.New()
	app.Delete("/cronjobs/:id", controller.Delete)
	response, err := app.Test(httptest.NewRequest("DELETE", "/cronjobs/"+created.ID, nil))

	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, response.StatusCode)

	jobs, err := manager.List(t.Context(), "")
	require.NoError(t, err)
	assert.Empty(t, jobs)
}
