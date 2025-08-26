package session

import (
	"context"
	"redditclone/pkg/user"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/dgrijalva/jwt-go"
	"github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.uber.org/zap"
)

const (
	useLogger = false

	username = "testusername"
)

func newTestRedisClient(addr string, password string) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{Addr: addr, Password: password, DB: 0})
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}
	return client, nil
}

func TestJWTSessionManager(t *testing.T) {
	logger := zap.NewNop()
	if useLogger {
		logger, _ = zap.NewDevelopment()
	}
	defer logger.Sync()

	// Local Redis instance
	mr, err := miniredis.Run()
	assert.Nil(t, err)
	defer mr.Close()

	redisClient, err := newTestRedisClient(mr.Addr(), "")
	assert.Nil(t, err)
	defer redisClient.Close()

	manager := MakeSessionsManager(logger.Sugar(), redisClient)

	userID := primitive.NewObjectID().Hex()
	u := &user.User{ID: userID, Username: username}

	// Test CreateSession
	token, err := manager.CreateSession(u)
	assert.Nil(t, err)
	assert.NotEmpty(t, token)

	// Test GetUserBySessionToken with valid token
	gotUser, err := manager.GetUserBySessionToken(token)
	assert.Nil(t, err)
	assert.Equal(t, u, gotUser)

	// Test GetUserBySessionToken with invalid token
	gotUser, err = manager.GetUserBySessionToken("")
	assert.ErrorIs(t, err, ErrNoAuth)

	// Test GetUserBySessionToken with empty token
	gotUser, err = manager.GetUserBySessionToken("")
	assert.ErrorIs(t, err, ErrNoAuth)

	// User is nil
	token, err = manager.CreateSession(nil)
	assert.Error(t, err)
}

func TestBadJWTFromRedis(t *testing.T) {
	logger := zap.NewNop()
	if useLogger {
		logger, _ = zap.NewDevelopment()
	}
	defer logger.Sync()

	// Local Redis instance
	mr, err := miniredis.Run()
	assert.Nil(t, err)
	defer mr.Close()
	redisClient, err := newTestRedisClient(mr.Addr(), "")
	assert.Nil(t, err)

	manager := MakeSessionsManager(logger.Sugar(), redisClient)

	// Invalid JWT token
	token := "abc"
	err = manager.RedisClient.Set(context.Background(), redisKeyPrefix+token, "id", time.Hour).Err()
	assert.Nil(t, err)
	_, err = manager.GetUserBySessionToken(token)
	assert.ErrorIs(t, err, ErrNoAuth)

	// No user in claims
	token, err = jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"not_user": map[string]string{"not_id": "", "not_username": ""},
		"exp":      time.Now().Add(time.Hour).Unix(),
	}).SignedString(secretKey)
	assert.Nil(t, err)
	err = manager.RedisClient.Set(context.Background(), redisKeyPrefix+token, "id", time.Hour).Err()
	assert.Nil(t, err)
	_, err = manager.GetUserBySessionToken(token)
	assert.ErrorIs(t, err, ErrNoAuth)

	// Redis client is closed
	redisClient.Close()

	_, err = manager.CreateSession(&user.User{Username: "abc"})
	assert.ErrorIs(t, err, ErrNoAuth)

	_, err = manager.GetUserBySessionToken(token)
	assert.ErrorIs(t, err, ErrNoAuth)
}
