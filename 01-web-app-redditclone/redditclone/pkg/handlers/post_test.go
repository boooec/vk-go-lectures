package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"redditclone/pkg/post"
	"redditclone/pkg/session"
	"redditclone/pkg/user"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.uber.org/zap"
)

func TestHandleCreatePost(t *testing.T) {
	repo := &mockPostRepo{}
	logger := zap.NewNop()
	if useLogger {
		logger, _ = zap.NewDevelopment()
	}
	defer logger.Sync()
	handler := PostHandler{Logger: logger.Sugar(), PostRepo: repo}

	// Valid
	{
		u := &user.User{ID: primitive.NewObjectID().Hex(), Username: username}
		p := &post.Post{Title: "title", Text: "text"}
		jsonReq, _ := json.Marshal(p)
		request, _ := http.NewRequest("POST", "/posts", strings.NewReader(string(jsonReq)))
		request = request.WithContext(session.ContextWithUser(context.Background(), u))

		response := httptest.NewRecorder()
		handler.HandleCreatePost(response, request)

		assert.Equal(t, http.StatusCreated, response.Code)
		actual := &post.Post{}
		json.Unmarshal(response.Body.Bytes(), actual)
		assert.Equal(t, "from CreatePost", actual.ID)
	}

	// Too long text
	{
		u := &user.User{ID: primitive.NewObjectID().Hex(), Username: username}
		p := &post.Post{Title: "title", Text: strings.Repeat("text", 1_000_000)}
		jsonReq, _ := json.Marshal(p)
		request, _ := http.NewRequest("POST", "/posts", strings.NewReader(string(jsonReq)))
		request = request.WithContext(session.ContextWithUser(context.Background(), u))

		response := httptest.NewRecorder()
		handler.HandleCreatePost(response, request)

		assert.Equal(t, http.StatusBadRequest, response.Code)
		assert.Equal(t, "payload too big\n", response.Body.String())
	}

	// No user in context
	{
		p := &post.Post{Title: "title", Text: "text"}
		jsonReq, _ := json.Marshal(p)
		request, _ := http.NewRequest("POST", "/posts", strings.NewReader(string(jsonReq)))

		response := httptest.NewRecorder()
		handler.HandleCreatePost(response, request)

		assert.Equal(t, http.StatusInternalServerError, response.Code)
		assert.Equal(t, "user is nil\n", response.Body.String())
	}

	// Not post in request
	{
		u := &user.User{ID: primitive.NewObjectID().Hex(), Username: username}
		jsonReq, _ := json.Marshal("")
		request, _ := http.NewRequest("POST", "/posts", strings.NewReader(string(jsonReq)))
		request = request.WithContext(session.ContextWithUser(context.Background(), u))

		response := httptest.NewRecorder()
		handler.HandleCreatePost(response, request)

		assert.Equal(t, http.StatusInternalServerError, response.Code)
		assert.Equal(t, "json.Unmarshal error\n", response.Body.String())
	}

	// CreatePost returns error
	{
		u := &user.User{Username: "CreatePost returns error"}
		p := &post.Post{Title: "title", Text: "text"}
		jsonReq, _ := json.Marshal(p)
		request, _ := http.NewRequest("POST", "/posts", strings.NewReader(string(jsonReq)))
		request = request.WithContext(session.ContextWithUser(context.Background(), u))

		response := httptest.NewRecorder()
		handler.HandleCreatePost(response, request)

		assert.Equal(t, http.StatusInternalServerError, response.Code)
		assert.Equal(t, "repo.CreatePost error\n", response.Body.String())
	}
}

func TestHandleCreateComment(t *testing.T) {
	repo := &mockPostRepo{}
	logger := zap.NewNop()
	if useLogger {
		logger, _ = zap.NewDevelopment()
	}
	defer logger.Sync()
	handler := PostHandler{Logger: logger.Sugar(), PostRepo: repo}

	// Valid
	{
		u := &user.User{ID: primitive.NewObjectID().Hex(), Username: username}
		var comm struct {
			Text string `json:"comment"`
		}
		comm.Text = "text"
		jsonReq, _ := json.Marshal(comm)
		request, _ := http.NewRequest("POST", "/post", strings.NewReader(string(jsonReq)))
		request = request.WithContext(session.ContextWithUser(context.Background(), u))
		request = mux.SetURLVars(request, map[string]string{"postID": "CreateComment"})

		response := httptest.NewRecorder()
		handler.HandleCreateComment(response, request)

		assert.Equal(t, http.StatusCreated, response.Code)
		actual := &post.Post{}
		json.Unmarshal(response.Body.Bytes(), actual)
		assert.Equal(t, "from CreateComment", actual.Title)
		assert.Equal(t, "from CreateComment", actual.Comments[0].ID)
		assert.Equal(t, comm.Text, actual.Comments[0].Text)
	}

	// Too long text
	{
		u := &user.User{ID: primitive.NewObjectID().Hex(), Username: username}
		var comm struct {
			Text string `json:"comment"`
		}
		comm.Text = strings.Repeat("text", 10000)
		jsonReq, _ := json.Marshal(comm)
		request, _ := http.NewRequest("POST", "/post", strings.NewReader(string(jsonReq)))
		request = request.WithContext(session.ContextWithUser(context.Background(), u))
		request = mux.SetURLVars(request, map[string]string{"postID": "CreateComment"})

		response := httptest.NewRecorder()
		handler.HandleCreateComment(response, request)

		assert.Equal(t, http.StatusBadRequest, response.Code)
		assert.Equal(t, "payload too big\n", response.Body.String())
	}

	// Comment is empty
	{
		u := &user.User{ID: primitive.NewObjectID().Hex(), Username: username}
		var comm struct {
			Text string `json:"comment"`
		}
		comm.Text = ""
		jsonReq, _ := json.Marshal(comm)
		request, _ := http.NewRequest("POST", "/post", strings.NewReader(string(jsonReq)))
		request = request.WithContext(session.ContextWithUser(context.Background(), u))
		request = mux.SetURLVars(request, map[string]string{"postID": "CreateComment"})

		response := httptest.NewRecorder()
		handler.HandleCreateComment(response, request)

		assert.Equal(t, http.StatusUnprocessableEntity, response.Code)
		assert.Equal(t,
			`{"errors":[{"location":"body","param":"comment","value":"","msg":"is required"}]}`+"\n",
			response.Body.String(),
		)
	}

	// No user in context
	{
		var comm struct {
			Text string `json:"comment"`
		}
		comm.Text = "text"
		jsonReq, _ := json.Marshal(comm)
		request, _ := http.NewRequest("POST", "/post", strings.NewReader(string(jsonReq)))
		request = mux.SetURLVars(request, map[string]string{"postID": "CreateComment"})

		response := httptest.NewRecorder()
		handler.HandleCreateComment(response, request)

		assert.Equal(t, http.StatusInternalServerError, response.Code)
		assert.Equal(t, "user is nil\n", response.Body.String())
	}

	// Not comment in request
	{
		u := &user.User{ID: primitive.NewObjectID().Hex(), Username: username}
		jsonReq, _ := json.Marshal("")
		request, _ := http.NewRequest("POST", "/post", strings.NewReader(string(jsonReq)))
		request = request.WithContext(session.ContextWithUser(context.Background(), u))

		response := httptest.NewRecorder()
		handler.HandleCreateComment(response, request)

		assert.Equal(t, http.StatusInternalServerError, response.Code)
		assert.Equal(t, "json.Unmarshal error\n", response.Body.String())
	}

	// CreatePost returns errNotFound
	{
		u := &user.User{ID: primitive.NewObjectID().Hex(), Username: username}
		var comm struct {
			Text string `json:"comment"`
		}
		comm.Text = "text"
		jsonReq, _ := json.Marshal(comm)
		request, _ := http.NewRequest("POST", "/post", strings.NewReader(string(jsonReq)))
		request = request.WithContext(session.ContextWithUser(context.Background(), u))
		request = mux.SetURLVars(request, map[string]string{"postID": "WrongID"})

		response := httptest.NewRecorder()
		handler.HandleCreateComment(response, request)

		assert.Equal(t, http.StatusBadRequest, response.Code)
		assert.Equal(t, "content not found\n", response.Body.String())
	}

	// CreatePost returns error
	{
		u := &user.User{ID: primitive.NewObjectID().Hex(), Username: username}
		var comm struct {
			Text string `json:"comment"`
		}
		comm.Text = "text"
		jsonReq, _ := json.Marshal(comm)
		request, _ := http.NewRequest("POST", "/post", strings.NewReader(string(jsonReq)))
		request = request.WithContext(session.ContextWithUser(context.Background(), u))
		request = mux.SetURLVars(request,
			map[string]string{"postID": "CreateComment returns error"})

		response := httptest.NewRecorder()
		handler.HandleCreateComment(response, request)

		assert.Equal(t, http.StatusInternalServerError, response.Code)
		assert.Equal(t, "repo.CreateComment error\n", response.Body.String())
	}
}

func TestHandleGetPosts(t *testing.T) {
	repo := &mockPostRepo{}
	logger := zap.NewNop()
	if useLogger {
		logger, _ = zap.NewDevelopment()
	}
	defer logger.Sync()
	handler := PostHandler{Logger: logger.Sugar(), PostRepo: repo}

	// Valid
	{
		request, _ := http.NewRequest("GET", "/posts", strings.NewReader(""))

		response := httptest.NewRecorder()
		handler.HandleGetPosts(response, request)

		assert.Equal(t, http.StatusOK, response.Code)
		var actual []post.Post
		json.Unmarshal(response.Body.Bytes(), &actual)
		assert.Equal(t, "from GetPosts", actual[0].Title)
	}

	// Valid by author
	{
		request, _ := http.NewRequest("GET", "/user", strings.NewReader(""))
		request = mux.SetURLVars(request, map[string]string{"username": "UserName"})

		response := httptest.NewRecorder()
		handler.HandleGetPosts(response, request)

		assert.Equal(t, http.StatusOK, response.Code)
		var actual []post.Post
		json.Unmarshal(response.Body.Bytes(), &actual)
		assert.Equal(t, "from GetPosts by author", actual[0].Title)
	}

	// Valid by category
	{
		request, _ := http.NewRequest("GET", "/posts", strings.NewReader(""))
		request = mux.SetURLVars(request, map[string]string{"category": "Category"})

		response := httptest.NewRecorder()
		handler.HandleGetPosts(response, request)

		assert.Equal(t, http.StatusOK, response.Code)
		var actual []post.Post
		json.Unmarshal(response.Body.Bytes(), &actual)
		assert.Equal(t, "from GetPosts by category", actual[0].Title)
	}

	// GetPosts returns error
	{
		request, _ := http.NewRequest("GET", "/posts", strings.NewReader(""))
		request = mux.SetURLVars(request, map[string]string{"username": "GetPosts returns error"})

		response := httptest.NewRecorder()
		handler.HandleGetPosts(response, request)

		assert.Equal(t, http.StatusInternalServerError, response.Code)
		assert.Equal(t, "repo.GetPosts error\n", response.Body.String())
	}
}

func TestHandleGetPost(t *testing.T) {
	repo := &mockPostRepo{}
	logger := zap.NewNop()
	if useLogger {
		logger, _ = zap.NewDevelopment()
	}
	defer logger.Sync()
	handler := PostHandler{Logger: logger.Sugar(), PostRepo: repo}

	// Valid
	{
		request, _ := http.NewRequest("GET", "/post", strings.NewReader(""))
		request = mux.SetURLVars(request, map[string]string{"postID": "GetPost"})

		response := httptest.NewRecorder()
		handler.HandleGetPost(response, request)

		assert.Equal(t, http.StatusOK, response.Code)
		actual := &post.Post{}
		json.Unmarshal(response.Body.Bytes(), actual)
		assert.Equal(t, "from GetPost", actual.Title)
	}

	// GetPost returns errNotFound
	{
		request, _ := http.NewRequest("GET", "/post", strings.NewReader(""))
		request = mux.SetURLVars(request, map[string]string{"postID": "WrongID"})

		response := httptest.NewRecorder()
		handler.HandleGetPost(response, request)

		assert.Equal(t, http.StatusBadRequest, response.Code)
		assert.Equal(t, `{"message":"content not found"}`+"\n", response.Body.String())
	}

	// GetPost returns nil post
	{
		request, _ := http.NewRequest("GET", "/post", strings.NewReader(""))
		request = mux.SetURLVars(request, map[string]string{"postID": "Return nil post"})

		response := httptest.NewRecorder()
		handler.HandleGetPost(response, request)

		assert.Equal(t, http.StatusInternalServerError, response.Code)
		assert.Equal(t, "post is nil\n", response.Body.String())
	}

	// GetPost returns error
	{
		request, _ := http.NewRequest("GET", "/post", strings.NewReader(""))
		request = mux.SetURLVars(request, map[string]string{"postID": "GetPost returns error"})

		response := httptest.NewRecorder()
		handler.HandleGetPost(response, request)

		assert.Equal(t, http.StatusInternalServerError, response.Code)
		assert.Equal(t, "repo.GetPost error\n", response.Body.String())
	}
}

func TestHandleVote(t *testing.T) {
	repo := &mockPostRepo{}
	logger := zap.NewNop()
	if useLogger {
		logger, _ = zap.NewDevelopment()
	}
	defer logger.Sync()
	handler := PostHandler{Logger: logger.Sugar(), PostRepo: repo}

	// Valid upvote
	{
		u := &user.User{ID: primitive.NewObjectID().Hex(), Username: username}
		request, _ := http.NewRequest("GET", "/post", strings.NewReader(""))
		request = request.WithContext(session.ContextWithUser(context.Background(), u))
		request = mux.SetURLVars(request, map[string]string{"postID": "Vote", "voteType": "up"})

		response := httptest.NewRecorder()
		handler.HandleVote(response, request)

		assert.Equal(t, http.StatusOK, response.Code)
		actual := &post.Post{}
		json.Unmarshal(response.Body.Bytes(), actual)
		assert.Equal(t, "from Vote", actual.Title)
	}

	// Valid downvote
	{
		u := &user.User{ID: primitive.NewObjectID().Hex(), Username: username}
		request, _ := http.NewRequest("GET", "/post", strings.NewReader(""))
		request = request.WithContext(session.ContextWithUser(context.Background(), u))
		request = mux.SetURLVars(request, map[string]string{"postID": "Vote", "voteType": "down"})

		response := httptest.NewRecorder()
		handler.HandleVote(response, request)

		assert.Equal(t, http.StatusOK, response.Code)
		actual := &post.Post{}
		json.Unmarshal(response.Body.Bytes(), actual)
		assert.Equal(t, "from Vote", actual.Title)
	}

	// No user in context
	{
		request, _ := http.NewRequest("GET", "/post", strings.NewReader(""))

		response := httptest.NewRecorder()
		handler.HandleVote(response, request)

		assert.Equal(t, http.StatusInternalServerError, response.Code)
		assert.Equal(t, "user is nil\n", response.Body.String())
	}

	// Vote returns error
	{
		u := &user.User{ID: primitive.NewObjectID().Hex(), Username: username}
		request, _ := http.NewRequest("GET", "/post", strings.NewReader(""))
		request = request.WithContext(session.ContextWithUser(context.Background(), u))
		request = mux.SetURLVars(request,
			map[string]string{"postID": "Vote returns error", "voteType": "up"})

		response := httptest.NewRecorder()
		handler.HandleVote(response, request)

		assert.Equal(t, http.StatusInternalServerError, response.Code)
		assert.Equal(t, "repo.Vote error\n", response.Body.String())
	}
}

func TestHandleDeletePost(t *testing.T) {
	repo := &mockPostRepo{}
	logger := zap.NewNop()
	if useLogger {
		logger, _ = zap.NewDevelopment()
	}
	defer logger.Sync()
	handler := PostHandler{Logger: logger.Sugar(), PostRepo: repo}

	// Valid
	{
		u := &user.User{ID: primitive.NewObjectID().Hex(), Username: username}
		request, _ := http.NewRequest("DELETE", "/post", strings.NewReader(""))
		request = request.WithContext(session.ContextWithUser(context.Background(), u))
		request = mux.SetURLVars(request, map[string]string{"postID": "DeletePost"})

		response := httptest.NewRecorder()
		handler.HandleDeletePost(response, request)

		assert.Equal(t, http.StatusOK, response.Code)
		assert.Equal(t, `{"message":"success"}`+"\n", response.Body.String())
	}

	// No user in context
	{
		p := &post.Post{Title: "title", Text: "text"}
		jsonReq, _ := json.Marshal(p)
		request, _ := http.NewRequest("POST", "/posts", strings.NewReader(string(jsonReq)))

		response := httptest.NewRecorder()
		handler.HandleDeletePost(response, request)

		assert.Equal(t, http.StatusInternalServerError, response.Code)
		assert.Equal(t, "user is nil\n", response.Body.String())
	}

	// DeletePost returns errNotAuthor
	{
		u := &user.User{ID: "wrong"}
		request, _ := http.NewRequest("DELETE", "/post", strings.NewReader(""))
		request = request.WithContext(session.ContextWithUser(context.Background(), u))
		request = mux.SetURLVars(request, map[string]string{"postID": "DeletePost"})

		response := httptest.NewRecorder()
		handler.HandleDeletePost(response, request)

		assert.Equal(t, http.StatusForbidden, response.Code)
		assert.Equal(t, "user not content's author\n", response.Body.String())
	}

	// DeletePost returns errNotFound
	{
		u := &user.User{ID: primitive.NewObjectID().Hex(), Username: username}
		request, _ := http.NewRequest("DELETE", "/post", strings.NewReader(""))
		request = request.WithContext(session.ContextWithUser(context.Background(), u))
		request = mux.SetURLVars(request, map[string]string{"postID": "Unknown"})

		response := httptest.NewRecorder()
		handler.HandleDeletePost(response, request)

		assert.Equal(t, http.StatusBadRequest, response.Code)
		assert.Equal(t, "content not found\n", response.Body.String())
	}

	// DeletePost returns error
	{
		u := &user.User{ID: primitive.NewObjectID().Hex(), Username: username}
		request, _ := http.NewRequest("DELETE", "/post", strings.NewReader(""))
		request = request.WithContext(session.ContextWithUser(context.Background(), u))
		request = mux.SetURLVars(request, map[string]string{"postID": "DeletePost returns error"})

		response := httptest.NewRecorder()
		handler.HandleDeletePost(response, request)

		assert.Equal(t, http.StatusInternalServerError, response.Code)
		assert.Equal(t, "repo.DeletePost error\n", response.Body.String())
	}
}

func TestHandleDeleteComment(t *testing.T) {
	repo := &mockPostRepo{}
	logger := zap.NewNop()
	if useLogger {
		logger, _ = zap.NewDevelopment()
	}
	defer logger.Sync()
	handler := PostHandler{Logger: logger.Sugar(), PostRepo: repo}

	// Valid
	{
		u := &user.User{ID: primitive.NewObjectID().Hex(), Username: username}
		request, _ := http.NewRequest("DELETE", "/post", strings.NewReader(""))
		request = request.WithContext(session.ContextWithUser(context.Background(), u))
		request = mux.SetURLVars(request,
			map[string]string{"postID": "DeleteComment", "commID": "DeleteComment"})

		response := httptest.NewRecorder()
		handler.HandleDeleteComment(response, request)

		assert.Equal(t, http.StatusOK, response.Code)
		actual := &post.Post{}
		json.Unmarshal(response.Body.Bytes(), actual)
		assert.Equal(t, "from DeleteComment", actual.Title)
	}

	// No user in context
	{
		request, _ := http.NewRequest("DELETE", "/post", strings.NewReader(""))

		response := httptest.NewRecorder()
		handler.HandleDeleteComment(response, request)

		assert.Equal(t, http.StatusInternalServerError, response.Code)
		assert.Equal(t, "user is nil\n", response.Body.String())
	}

	// DeleteComment returns errNotAuthor
	{
		u := &user.User{ID: "wrong", Username: username}
		request, _ := http.NewRequest("DELETE", "/post", strings.NewReader(""))
		request = request.WithContext(session.ContextWithUser(context.Background(), u))
		request = mux.SetURLVars(request,
			map[string]string{"postID": "DeleteComment", "commID": "DeleteComment"})

		response := httptest.NewRecorder()
		handler.HandleDeleteComment(response, request)

		assert.Equal(t, http.StatusForbidden, response.Code)
		assert.Equal(t, "user not content's author\n", response.Body.String())
	}

	// DeleteComment returns errNotFound
	{
		u := &user.User{ID: primitive.NewObjectID().Hex(), Username: username}
		request, _ := http.NewRequest("DELETE", "/post", strings.NewReader(""))
		request = request.WithContext(session.ContextWithUser(context.Background(), u))
		request = mux.SetURLVars(request, map[string]string{"postID": "wrong", "commID": "wrong"})

		response := httptest.NewRecorder()
		handler.HandleDeleteComment(response, request)

		assert.Equal(t, http.StatusBadRequest, response.Code)
		assert.Equal(t, "content not found\n", response.Body.String())
	}

	// DeleteComment returns error
	{
		u := &user.User{ID: primitive.NewObjectID().Hex(), Username: username}
		request, _ := http.NewRequest("DELETE", "/post", strings.NewReader(""))
		request = request.WithContext(session.ContextWithUser(context.Background(), u))
		request = mux.SetURLVars(request, map[string]string{
			"postID": "DeleteComment returns error", "commID": "DeleteComment returns error"})

		response := httptest.NewRecorder()
		handler.HandleDeleteComment(response, request)

		assert.Equal(t, http.StatusInternalServerError, response.Code)
		assert.Equal(t, "repo.DeleteComment error\n", response.Body.String())
	}
}
