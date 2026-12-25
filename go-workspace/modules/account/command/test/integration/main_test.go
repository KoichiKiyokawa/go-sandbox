package integration

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"testing"

	"go-workspace-module-account/command/infra"
	uiapi "go-workspace-module-account/command/ui/api"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/google/uuid"
	_ "github.com/mattn/go-sqlite3"
	"github.com/samber/do/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegration_CreateAccount(t *testing.T) {
	_, api := humatest.New(t)

	db, err := sql.Open("sqlite3", ":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	i := do.New()
	do.ProvideValue(i, db)
	do.ProvideValue[huma.API](i, api)
	do.Provide(i, infra.NewDao)
	do.Provide(i, uiapi.NewHandler)
	handler := do.MustInvoke[*uiapi.Handler](i)
	handler.RegisterAll()

	t.Run("valid email", func(t *testing.T) {
		resp := api.Post("/accounts", map[string]any{"Email": "test@example.com"})
		require.Equal(t, http.StatusOK, resp.Code)

		var body struct{ ID string }
		require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &body))
		assert.NoError(t, uuid.Validate(body.ID))
	})

	t.Run("invalid email", func(t *testing.T) {
		resp := api.Post("/accounts", map[string]any{"Email": "invalid"})
		assert.Equal(t, http.StatusBadRequest, resp.Code)
	})
}
