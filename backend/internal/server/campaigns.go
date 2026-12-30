package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/content"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/campaign"
)

// maxKeyLength is far more than a random key needs.
const maxKeyLength = 100

// listedCampaigns is how many campaigns the page with all campaigns shows.
const listedCampaigns = 20

type draftRequest struct {
	Rule json.RawMessage `json:"rule"`
	content.Draft
}

type editRequest struct {
	// Version is the one that the marketer edited.
	Version int `json:"version"`
	draftRequest
}

type campaignResponse struct {
	ID      int64        `json:"id"`
	Version int          `json:"version"`
	Status  string       `json:"status"`
	Rule    ruleResponse `json:"rule"`
	content.Draft
	CreatedAt  time.Time  `json:"created_at"`
	ApprovedAt *time.Time `json:"approved_at"`
}

type campaignsResponse struct {
	Campaigns []campaignResponse `json:"campaigns"`
}

// createCampaign can be repeated safely with the same Idempotency-Key. The answer is
// then the draft from the first time, even when this request has other texts.
func createCampaign(store campaign.Store) echo.HandlerFunc {
	return func(c *echo.Context) error {
		key := c.Request().Header.Get("Idempotency-Key")
		if len(key) > maxKeyLength {
			return sendError(c, http.StatusBadRequest, "the Idempotency-Key is too long")
		}
		var request draftRequest
		if status, err := readJSON(c, maxCampaignKB, &request); err != nil {
			return sendError(c, status, err.Error())
		}
		details, err := campaign.Check(request.Rule, request.Draft)
		if err != nil {
			return sendError(c, http.StatusBadRequest, err.Error())
		}
		saved, err := store.Create(c.Request().Context(), key, details)
		if err != nil {
			return sendCampaignError(c, err)
		}
		return c.JSON(http.StatusCreated, newCampaignResponse(saved))
	}
}

func updateCampaign(store campaign.Store) echo.HandlerFunc {
	return func(c *echo.Context) error {
		id, err := campaignID(c)
		if err != nil {
			return sendCampaignError(c, err)
		}
		var request editRequest
		if status, err := readJSON(c, maxCampaignKB, &request); err != nil {
			return sendError(c, status, err.Error())
		}
		if request.Version == 0 {
			return sendError(c, http.StatusBadRequest, "version is missing")
		}
		details, err := campaign.Check(request.Rule, request.Draft)
		if err != nil {
			return sendError(c, http.StatusBadRequest, err.Error())
		}
		saved, err := store.Update(c.Request().Context(), id, request.Version, details)
		if err != nil {
			return sendCampaignError(c, err)
		}
		return c.JSON(http.StatusOK, newCampaignResponse(saved))
	}
}

func getCampaign(store campaign.Store) echo.HandlerFunc {
	return func(c *echo.Context) error {
		id, err := campaignID(c)
		if err != nil {
			return sendCampaignError(c, err)
		}
		saved, err := store.Get(c.Request().Context(), id)
		if err != nil {
			return sendCampaignError(c, err)
		}
		return c.JSON(http.StatusOK, newCampaignResponse(saved))
	}
}

// listCampaigns only lists the approved ones with ?status=approved.
func listCampaigns(store campaign.Store) echo.HandlerFunc {
	return func(c *echo.Context) error {
		read := store.Latest
		switch c.QueryParam("status") {
		case "":
		case "approved":
			read = store.LastApproved
		default:
			return sendError(c, http.StatusBadRequest, "status can only be approved")
		}
		campaigns, err := read(c.Request().Context(), listedCampaigns)
		if err != nil {
			return sendCampaignError(c, err)
		}
		response := campaignsResponse{Campaigns: []campaignResponse{}}
		for _, saved := range campaigns {
			response.Campaigns = append(response.Campaigns, newCampaignResponse(saved))
		}
		return c.JSON(http.StatusOK, response)
	}
}

func approveCampaign(store campaign.Store) echo.HandlerFunc {
	return func(c *echo.Context) error {
		id, err := campaignID(c)
		if err != nil {
			return sendCampaignError(c, err)
		}
		// Version is the one that the marketer saw.
		var request struct {
			Version int `json:"version"`
		}
		if status, err := readJSON(c, maxCampaignKB, &request); err != nil {
			return sendError(c, status, err.Error())
		}
		if request.Version == 0 {
			return sendError(c, http.StatusBadRequest, "version is missing")
		}
		approved, err := store.Approve(c.Request().Context(), id, request.Version)
		if err != nil {
			return sendCampaignError(c, err)
		}
		return c.JSON(http.StatusOK, newCampaignResponse(approved))
	}
}

func campaignID(c *echo.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return 0, campaign.ErrNotFound
	}
	return id, nil
}

// sendCampaignError only logs an unexpected cause, because it can contain connection
// details.
func sendCampaignError(c *echo.Context, err error) error {
	for known, status := range map[error]int{
		campaign.ErrNotFound: http.StatusNotFound,
		campaign.ErrChanged:  http.StatusConflict,
		campaign.ErrApproved: http.StatusConflict,
		campaign.ErrNobody:   http.StatusUnprocessableEntity,
	} {
		if errors.Is(err, known) {
			return sendError(c, status, known.Error())
		}
	}
	if c.Request().Context().Err() != nil {
		return c.NoContent(statusClientClosedRequest)
	}
	c.Logger().Error("campaign request failed", "error", err)
	return sendError(c, http.StatusInternalServerError, "could not save or read the campaign")
}

func newCampaignResponse(saved campaign.Campaign) campaignResponse {
	status := "draft"
	if saved.ApprovedAt != nil {
		status = "approved"
	}
	return campaignResponse{
		ID:         saved.ID,
		Version:    saved.Version,
		Status:     status,
		Rule:       ruleResponse{saved.Rule.Conditions()},
		Draft:      saved.Content.Draft(),
		CreatedAt:  saved.CreatedAt,
		ApprovedAt: saved.ApprovedAt,
	}
}
