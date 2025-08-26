package handlers

import (
	"redditclone/pkg/post"
	"redditclone/pkg/session"
	"redditclone/pkg/user"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/pkg/errors"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

const (
	// useLogger: true -> mocked repo's logger will print logs to stdout, otherwise it won't.
	useLogger = false

	username           = "Username"
	password           = "Password"
	authorizedUsername = "authorizedUsername"
)

var (
	testSecretKey = []byte("abc")

	existingToken = jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user": map[string]string{
			"id":       primitive.NewObjectID().Hex(),
			"username": authorizedUsername,
		},
		"exp": time.Now().Add(time.Hour).Unix(),
	})
)

type mockPostRepo struct{}

// CreatePost adds post to database and fills postID in Post.
func (repo *mockPostRepo) CreatePost(p *post.Post) error {
	if p.Author.Username == "CreatePost returns error" {
		return errors.New("error creating post")
	}
	p.ID = "from CreatePost"
	return nil
}

func (repo *mockPostRepo) CreateComment(postID string, comm post.Comment) (*post.Post, error) {
	switch postID {
	case "CreateComment returns error":
		return nil, errors.New("error creating comment")
	case "CreateComment":
		comm.ID = "from CreateComment"
		return &post.Post{
			Title:    "from CreateComment",
			Comments: []post.Comment{comm},
		}, nil
	}
	return nil, post.ErrNotFound
}

// GetPosts returns posts sorted by (Score DESC, len(Comments) DESC, Created DESC).
func (repo *mockPostRepo) GetPosts(author, category string) ([]post.Post, error) {
	if author == "GetPosts returns error" {
		return nil, errors.New("error exporting posts")
	}
	if author != "" {
		return []post.Post{{Title: "from GetPosts by author"}}, nil
	}
	if category != "" {
		return []post.Post{{Title: "from GetPosts by category"}}, nil
	}
	return []post.Post{{Title: "from GetPosts"}}, nil
}

func (repo *mockPostRepo) GetPost(postID string) (*post.Post, error) {
	switch postID {
	case "GetPost returns error":
		return nil, errors.New("error exporting post")
	case "Return nil post":
		return nil, nil
	case "GetPost":
		return &post.Post{ID: postID, Title: "from GetPost"}, nil
	}
	return nil, post.ErrNotFound
}

func (repo *mockPostRepo) Vote(userID, postID string, voteScore int) (*post.Post, error) {
	switch postID {
	case "Vote returns error":
		return nil, errors.New("error setting vote")
	case "Vote":
		return &post.Post{Title: "from Vote"}, nil
	}
	return nil, nil
}

func (repo *mockPostRepo) DeletePost(postID, authorID string) error {
	if authorID == "wrong" {
		return post.ErrNotAuthor
	}
	switch postID {
	case "DeletePost":
		return nil
	case "DeletePost returns error":
		return errors.New("error deleting post")
	}
	return post.ErrNotFound
}

func (repo *mockPostRepo) DeleteComment(postID, commID, authorID string) (*post.Post, error) {
	if authorID == "wrong" {
		return nil, post.ErrNotAuthor
	}
	switch postID {
	case "DeleteComment":
		return &post.Post{Title: "from DeleteComment"}, nil
	case "DeleteComment returns error":
		return nil, errors.New("error deleting post")
	}
	return nil, post.ErrNotFound
}

type mockUserRepo struct{}

// CreateUser creates new user and fills userID in user.
func (repo *mockUserRepo) CreateUser(u *user.User) error {
	switch u.Username {
	case "CreateUser returns error":
		return errors.New("error creating post")
	case "CreateUser returns ErrAlreadyRegistered":
		return user.ErrAlreadyRegistered
	}
	u.ID = primitive.NewObjectID().Hex()
	return nil
}

// Authorize fills userID in user if login-password valid and returns error otherwise.
func (repo *mockUserRepo) Authorize(u *user.User) error {
	switch u.Username {
	case "Authorize returns ErrUserNotFound":
		return user.ErrUserNotFound
	case "Authorize returns ErrWrongPassword":
		return user.ErrWrongPassword
	case "Authorize returns error":
		return errors.New("user authorization error")
	}
	u.ID = primitive.NewObjectID().Hex()
	return nil
}

type mockSessionsManager struct{}

// CreateSession creates new session for user and returns token.
func (manager *mockSessionsManager) CreateSession(u *user.User) (string, error) {
	if u.Username == "CreateSession returns error" {
		return "", errors.New("error creating session")
	}
	return "from CreateSession", nil
}

// GetUserBySessionToken returns user authorized by token or ErrNoAuth if token invalid.
func (manager *mockSessionsManager) GetUserBySessionToken(tokenString string) (*user.User, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return testSecretKey, nil
	})
	if err != nil || !token.Valid {
		return nil, session.ErrNoAuth
	}
	claims := token.Claims.(jwt.MapClaims)
	unpacked := claims["user"].(map[string]interface{})
	u := &user.User{
		ID:       unpacked["id"].(string),
		Username: unpacked["username"].(string),
	}
	return u, nil
}
