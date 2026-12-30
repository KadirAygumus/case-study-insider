package server

import (
	"errors"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/campaign"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/chat"
)

const (
	// Room for a long chat, because the page always sends all of it.
	maxChatKB = 512
	// listedChats is how many unfinished chats the page with all campaigns shows.
	listedChats = 20
)

type chatRequest struct {
	CampaignID *int64         `json:"campaign_id"`
	Messages   []chat.Message `json:"messages"`
}

type chatResponse struct {
	ID         string         `json:"id"`
	CampaignID *int64         `json:"campaign_id"`
	Messages   []chat.Message `json:"messages"`
}

// unfinishedChat only has the first message, because the list shows no more.
type unfinishedChat struct {
	ID        string    `json:"id"`
	Request   string    `json:"request"`
	CreatedAt time.Time `json:"created_at"`
}

// saveChat can be repeated safely, because the page chooses the id and sends the whole
// chat every time.
func saveChat(store chat.Store) echo.HandlerFunc {
	return func(c *echo.Context) error {
		var request chatRequest
		if status, err := readJSON(c, maxChatKB, &request); err != nil {
			return sendError(c, status, err.Error())
		}
		changed := chat.Chat{ID: c.Param("id"), CampaignID: request.CampaignID, Messages: request.Messages}
		if err := chat.Check(changed); err != nil {
			return sendError(c, http.StatusBadRequest, err.Error())
		}
		if err := store.Save(c.Request().Context(), changed); err != nil {
			return sendChatError(c, err)
		}
		return c.JSON(http.StatusOK, newChatResponse(changed))
	}
}

func getChat(store chat.Store) echo.HandlerFunc {
	return func(c *echo.Context) error {
		saved, err := store.Get(c.Request().Context(), c.Param("id"))
		if err != nil {
			return sendChatError(c, err)
		}
		return c.JSON(http.StatusOK, newChatResponse(saved))
	}
}

func getCampaignChat(store chat.Store) echo.HandlerFunc {
	return func(c *echo.Context) error {
		id, err := campaignID(c)
		if err != nil {
			return sendError(c, http.StatusNotFound, campaign.ErrNotFound.Error())
		}
		saved, err := store.OfCampaign(c.Request().Context(), id)
		if err != nil {
			return sendChatError(c, err)
		}
		return c.JSON(http.StatusOK, newChatResponse(saved))
	}
}

func listUnfinishedChats(store chat.Store) echo.HandlerFunc {
	return func(c *echo.Context) error {
		chats, err := store.Unfinished(c.Request().Context(), listedChats)
		if err != nil {
			return sendChatError(c, err)
		}
		response := struct {
			Chats []unfinishedChat `json:"chats"`
		}{Chats: []unfinishedChat{}}
		for _, saved := range chats {
			response.Chats = append(response.Chats, unfinishedChat{ID: saved.ID, Request: saved.Messages[0].Text, CreatedAt: saved.CreatedAt})
		}
		return c.JSON(http.StatusOK, response)
	}
}

func newChatResponse(saved chat.Chat) chatResponse {
	return chatResponse{ID: saved.ID, CampaignID: saved.CampaignID, Messages: saved.Messages}
}

func sendChatError(c *echo.Context, err error) error {
	switch {
	case errors.Is(err, chat.ErrNotFound):
		return sendError(c, http.StatusNotFound, chat.ErrNotFound.Error())
	case errors.Is(err, chat.ErrUnknownCampaign):
		return sendError(c, http.StatusUnprocessableEntity, chat.ErrUnknownCampaign.Error())
	case c.Request().Context().Err() != nil:
		return c.NoContent(statusClientClosedRequest)
	}
	c.Logger().Error("chat request failed", "error", err)
	return sendError(c, http.StatusInternalServerError, "could not save or read the chat")
}
