package friend

import (
	"time"

	"github.com/SoWieMarkus/schmubble/new/internal/user"
)

type FriendResponse struct {
	User   user.SummaryResponse `json:"user"`
	Online bool                 `json:"online"`
	// When the request was accepted.
	Since time.Time `json:"since"`
}

type RequestResponse struct {
	User      user.SummaryResponse `json:"user"`
	CreatedAt time.Time            `json:"createdAt"`
}

type OverviewResponse struct {
	Friends []FriendResponse `json:"friends"`
	// Requests other users sent to me.
	Incoming []RequestResponse `json:"incoming"`
	// Requests I sent that are not answered yet.
	Outgoing []RequestResponse `json:"outgoing"`
}

type SendRequestBody struct {
	Username string `json:"username" validate:"required,max=24" example:"anna"`
}

type SendRequestResponse struct {
	// "outgoing" for a new request, "friends" when it accepted a request
	// of the other user.
	Relation user.Relation `json:"relation" enums:"outgoing,friends"`
}

func toOverviewResponse(o Overview) OverviewResponse {
	resp := OverviewResponse{
		Friends:  make([]FriendResponse, len(o.Friends)),
		Incoming: make([]RequestResponse, len(o.Incoming)),
		Outgoing: make([]RequestResponse, len(o.Outgoing)),
	}
	for i, f := range o.Friends {
		since := f.CreatedAt
		if f.RespondedAt != nil {
			since = *f.RespondedAt
		}
		resp.Friends[i] = FriendResponse{User: user.ToSummary(f.Other), Online: f.Online, Since: since}
	}
	for i, r := range o.Incoming {
		resp.Incoming[i] = RequestResponse{User: user.ToSummary(r.Other), CreatedAt: r.CreatedAt}
	}
	for i, r := range o.Outgoing {
		resp.Outgoing[i] = RequestResponse{User: user.ToSummary(r.Other), CreatedAt: r.CreatedAt}
	}
	return resp
}
