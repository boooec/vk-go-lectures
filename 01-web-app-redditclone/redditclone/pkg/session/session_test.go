package session

import (
	"context"
	"redditclone/pkg/user"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func Test(t *testing.T) {
	var u *user.User
	assert.Equal(t, u, UserFromContext(ContextWithUser(context.Background(), u)))
	u = &user.User{ID: primitive.NewObjectID().Hex(), Username: "testusername"}
	assert.Equal(t, u, UserFromContext(ContextWithUser(context.Background(), u)))
}
