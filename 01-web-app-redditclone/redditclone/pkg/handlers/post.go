package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"redditclone/pkg/post"
	"redditclone/pkg/session"

	"github.com/gorilla/mux"
	"github.com/pkg/errors"
	"go.uber.org/zap"
)

// PostHandler will NOT check if user is authorized.
type PostHandler struct {
	Logger   *zap.SugaredLogger
	PostRepo post.PostRepo
}

func (handler *PostHandler) HandleCreatePost(w http.ResponseWriter, r *http.Request) {
	u := session.UserFromContext(r.Context())
	if u == nil {
		handler.Logger.Errorln("user is nil")
		http.Error(w, "user is nil", http.StatusInternalServerError)
		return
	}

	body, err := io.ReadAll(r.Body)
	r.Body.Close()
	if err != nil {
		handler.Logger.Errorln(err)
		http.Error(w, "io.ReadAll error", http.StatusInternalServerError)
		return
	}

	p := &post.Post{}
	if err = json.Unmarshal(body, p); err != nil || p == nil {
		handler.Logger.Errorln(err, p)
		http.Error(w, "json.Unmarshal error", http.StatusInternalServerError)
		return
	}

	if len(p.Text) > 1_000_000 {
		http.Error(w, "payload too big", http.StatusBadRequest)
		return
	}

	p.Author = *u
	p.Comments = make([]post.Comment, 0)
	p.Created = time.Now()
	p.Score = 1
	p.UpvotePercentage = 100
	p.Votes = []post.Vote{{UserID: u.ID, Vote: 1}}

	if err = handler.PostRepo.CreatePost(p); err != nil || p == nil {
		handler.Logger.Errorln(err, p)
		http.Error(w, "repo.CreatePost error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err = json.NewEncoder(w).Encode(p); err != nil {
		handler.Logger.Errorln(err)
		http.Error(w, "json.NewEncoder(w).Encode error", http.StatusInternalServerError)
	}
}

func (handler *PostHandler) HandleCreateComment(w http.ResponseWriter, r *http.Request) {
	u := session.UserFromContext(r.Context())
	if u == nil {
		handler.Logger.Errorln("user is nil")
		http.Error(w, "user is nil", http.StatusInternalServerError)
		return
	}

	body, errReadAll := io.ReadAll(r.Body)
	if errReadAll != nil {
		handler.Logger.Errorln(errReadAll)
		http.Error(w, "io.ReadAll error", http.StatusInternalServerError)
		return
	}
	r.Body.Close()

	var text struct {
		Comment string `json:"comment"`
	}
	if err := json.Unmarshal(body, &text); err != nil {
		handler.Logger.Errorln(err, text)
		http.Error(w, "json.Unmarshal error", http.StatusInternalServerError)
		return
	}

	if len(text.Comment) > 10_000 {
		http.Error(w, "payload too big", http.StatusBadRequest)
		return
	}

	if text.Comment == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		err := json.NewEncoder(w).Encode(ErrorsResponse{
			Errors: []ErrorResponse{
				{
					Location: "body",
					Param:    "comment",
					Msg:      "is required",
				},
			},
		})
		if err != nil {
			handler.Logger.Errorln(err)
			http.Error(w, "json.NewEncoder(w).Encode error", http.StatusInternalServerError)
		}
		return
	}

	comm := post.Comment{
		Author:  *u,
		Text:    text.Comment,
		Created: time.Now(),
	}

	p, errCreateComment := handler.PostRepo.CreateComment(mux.Vars(r)["postID"], comm)
	if errCreateComment != nil {
		if errors.Is(errCreateComment, post.ErrNotFound) {
			http.Error(w, post.ErrNotFound.Error(), http.StatusBadRequest)
		} else {
			handler.Logger.Errorln(errCreateComment)
			http.Error(w, "repo.CreateComment error", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(p); err != nil {
		handler.Logger.Errorln(err)
		http.Error(w, "json.NewEncoder(w).Encode error", http.StatusInternalServerError)
	}
}

func (handler *PostHandler) HandleGetPosts(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	posts, err := handler.PostRepo.GetPosts(vars["username"], vars["category"])
	if err != nil {
		handler.Logger.Errorln(err)
		http.Error(w, "repo.GetPosts error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err = json.NewEncoder(w).Encode(posts); err != nil {
		handler.Logger.Errorln(err)
		http.Error(w, "json.NewEncoder(w).Encode error", http.StatusInternalServerError)
	}
}

func (handler *PostHandler) HandleGetPost(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	p, err := handler.PostRepo.GetPost(vars["postID"])
	if err != nil {
		if !errors.Is(err, post.ErrNotFound) {
			handler.Logger.Errorln(err)
			http.Error(w, "repo.GetPost error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		err = json.NewEncoder(w).Encode(map[string]string{
			"message": post.ErrNotFound.Error(),
		})
		if err != nil {
			handler.Logger.Errorln(err)
			http.Error(w, "json.NewEncoder(w).Encode error", http.StatusInternalServerError)
		}
		return
	}
	if p == nil {
		handler.Logger.Errorln("post is nil")
		http.Error(w, "post is nil", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err = json.NewEncoder(w).Encode(p); err != nil {
		handler.Logger.Errorln(err)
		http.Error(w, "json.NewEncoder(w).Encode error", http.StatusInternalServerError)
	}
}

func (handler *PostHandler) HandleVote(w http.ResponseWriter, r *http.Request) {
	u := session.UserFromContext(r.Context())
	if u == nil {
		handler.Logger.Errorln("user is nil")
		http.Error(w, "user is nil", http.StatusInternalServerError)
		return
	}

	vars := mux.Vars(r)
	postID := vars["postID"]
	voteScore := 0

	// voteType should be "un", "up" or "down"
	switch vars["voteType"] {
	case "up":
		voteScore = 1
	case "down":
		voteScore = -1
	}

	p, err := handler.PostRepo.Vote(u.ID, postID, voteScore)
	if err != nil {
		handler.Logger.Errorln(err)
		http.Error(w, "repo.Vote error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err = json.NewEncoder(w).Encode(p); err != nil {
		handler.Logger.Errorln(err)
		http.Error(w, "json.NewEncoder(w).Encode error", http.StatusInternalServerError)
	}
}

func (handler *PostHandler) HandleDeletePost(w http.ResponseWriter, r *http.Request) {
	u := session.UserFromContext(r.Context())
	if u == nil {
		handler.Logger.Errorln("user is nil")
		http.Error(w, "user is nil", http.StatusInternalServerError)
		return
	}

	if err := handler.PostRepo.DeletePost(mux.Vars(r)["postID"], u.ID); err != nil {
		switch {
		case errors.Is(err, post.ErrNotFound):
			http.Error(w, post.ErrNotFound.Error(), http.StatusBadRequest)
		case errors.Is(err, post.ErrNotAuthor):
			http.Error(w, post.ErrNotAuthor.Error(), http.StatusForbidden)
		default:
			handler.Logger.Errorln(err)
			http.Error(w, "repo.DeletePost error", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	err := json.NewEncoder(w).Encode(map[string]string{
		"message": "success",
	})
	if err != nil {
		handler.Logger.Errorln(err)
		http.Error(w, "json.NewEncoder(w).Encode error", http.StatusInternalServerError)
	}
}

func (handler *PostHandler) HandleDeleteComment(w http.ResponseWriter, r *http.Request) {
	u := session.UserFromContext(r.Context())
	if u == nil {
		handler.Logger.Errorln("user is nil")
		http.Error(w, "user is nil", http.StatusInternalServerError)
		return
	}

	vars := mux.Vars(r)
	p, err := handler.PostRepo.DeleteComment(vars["postID"], vars["commID"], u.ID)
	if err != nil {
		switch {
		case errors.Is(err, post.ErrNotFound):
			http.Error(w, post.ErrNotFound.Error(), http.StatusBadRequest)
		case errors.Is(err, post.ErrNotAuthor):
			http.Error(w, post.ErrNotAuthor.Error(), http.StatusForbidden)
		default:
			handler.Logger.Errorln(err)
			http.Error(w, "repo.DeleteComment error", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err = json.NewEncoder(w).Encode(p); err != nil {
		handler.Logger.Errorln(err)
		http.Error(w, "json.NewEncoder(w).Encode error", http.StatusInternalServerError)
	}
}
