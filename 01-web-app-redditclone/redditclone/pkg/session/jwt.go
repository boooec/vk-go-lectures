package session

import (
	"context"
	"time"

	"redditclone/pkg/user"

	"github.com/dgrijalva/jwt-go"
	"github.com/go-redis/redis/v8"
	"github.com/pkg/errors"
	"go.uber.org/zap"
)

var (
	secretKey      = []byte("Hfs9N6g2QtvtnKQZ6tLh0OwNE8ot2ZsF1fS4Dm6MFryt3qyHOa") // Use secret manager in prod.
	redisKeyPrefix = "jwt:"
)

type RedisManager struct {
	Logger      *zap.SugaredLogger
	RedisClient *redis.Client
}

func MakeSessionsManager(logger *zap.SugaredLogger, redisClient *redis.Client) *RedisManager {
	return &RedisManager{Logger: logger, RedisClient: redisClient}
}

// CreateSession creates new session for user and returns token.
func (manager *RedisManager) CreateSession(u *user.User) (string, error) {
	if u == nil || u.Username == "" {
		return "", errors.New("user is nil or username empty")
	}

	// Generate JWT token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user": map[string]string{
			"id":       u.ID,
			"username": u.Username,
		},
		"exp": time.Now().Add(SessionExpirationTime).Unix(),
	})

	tokenString, err := token.SignedString(secretKey)
	if err != nil {
		manager.Logger.Errorln(err)
		return "", ErrNoAuth
	}

	// Store token in Redis
	redisKey := redisKeyPrefix + tokenString
	expiration := SessionExpirationTime

	err = manager.RedisClient.Set(
		context.Background(), redisKey, u.ID, expiration,
	).Err()

	if err != nil {
		manager.Logger.Errorln(err)
		return "", ErrNoAuth
	}

	manager.Logger.Infof("created session for user %v (%v)", u.ID, u.Username)
	return tokenString, nil
}

// GetUserBySessionToken returns user authorized by token or ErrNoAuth if token invalid.
func (manager *RedisManager) GetUserBySessionToken(tokenString string) (*user.User, error) {
	// Check if Redis contains token
	redisKey := redisKeyPrefix + tokenString
	res, err := manager.RedisClient.Get(context.Background(), redisKey).Result()
	if err != nil || res == "" {
		if err != redis.Nil {
			manager.Logger.Errorln(err)
		}
		return nil, ErrNoAuth
	}

	// Parse JWT claims
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return secretKey, nil
	})
	if err != nil || !token.Valid {
		return nil, ErrNoAuth
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		manager.Logger.Errorln("cannot get jwt.MapClaims from claims:", token.Claims)
		return nil, ErrNoAuth
	}

	unpacked, ok := claims["user"].(map[string]interface{})
	if !ok {
		manager.Logger.Errorln("cannot get user.User from claims:", claims)
		return nil, ErrNoAuth
	}

	u := &user.User{
		ID:       unpacked["id"].(string),
		Username: unpacked["username"].(string),
	}

	return u, nil
}
