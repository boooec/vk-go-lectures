package post

import (
	"time"

	"redditclone/pkg/user"

	"github.com/pkg/errors"
)

type Post struct {
	Score            int       `json:"score"`
	Views            int       `json:"views"`
	Type             string    `json:"type"`
	Title            string    `json:"title"`
	URL              string    `json:"url,omitempty"`
	Author           user.User `json:"author"`
	Category         string    `json:"category"`
	Text             string    `json:"text,omitempty"`
	Votes            []Vote    `json:"votes"`
	Comments         []Comment `json:"comments"`
	Created          time.Time `json:"created"`
	UpvotePercentage float32   `json:"upvotePercentage"`
	ID               string    `json:"id" bson:"_id,omitempty"`
}

type Vote struct {
	UserID string `json:"user"`
	Vote   int    `json:"vote"`
}

type Comment struct {
	Author  user.User `json:"author"`
	Text    string    `json:"body"`
	Created time.Time `json:"created"`
	ID      string    `json:"id"`
}

var (
	ErrNotFound  = errors.New("content not found")
	ErrNotAuthor = errors.New("user not content's author")
)

type PostRepo interface {
	// CreatePost adds post to database and fills postID in Post.
	CreatePost(p *Post) error

	CreateComment(postID string, comm Comment) (*Post, error)

	// GetPosts returns posts sorted by (Score DESC, len(Comments) DESC, Created DESC).
	GetPosts(author, category string) ([]Post, error)

	GetPost(postID string) (*Post, error)

	Vote(userID, postID string, voteScore int) (*Post, error)

	DeletePost(postID, authorID string) error

	DeleteComment(postID, commID, authorID string) (*Post, error)
}
