package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"

	"redditclone/pkg/handlers"
	"redditclone/pkg/middleware"
	"redditclone/pkg/post"
	"redditclone/pkg/session"
	"redditclone/pkg/user"

	"github.com/go-redis/redis/v8"
	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

const (
	mySQLURI = "root:123123123@tcp(mysql:3306)/redditclone"
	mongoURI = "mongodb://mongodb:27017"
	redisURI = "redis:6379"
)

func main() {
	log.Println("main.go runned")

	// Init zap.SugaredLogger
	zapLogger := initLogger()
	defer func() {
		if err := zapLogger.Sync(); err != nil {
			log.Fatalln(err)
		}
	}()
	logger := zapLogger.Sugar()

	// Init MySQL connection to store users
	db, err := sql.Open("mysql", mySQLURI)
	if err != nil {
		logger.Errorln(err)
		return
	}
	defer func() {
		if err = db.Close(); err != nil {
			logger.Errorln(err)
		}
	}()
	var count int
	err = db.QueryRow(
		"SELECT COUNT(*) FROM users",
	).Scan(&count)
	logger.Infof("Found info about %d users in SQL", count)

	// Init MongoDB connection to store posts and comments
	clientOptions := options.Client().ApplyURI(mongoURI)
	client, err := mongo.Connect(context.Background(), clientOptions)
	if err != nil {
		logger.Errorln(err)
		return
	}

	// Init Redis connection to store users' sessions
	redisClient := redis.NewClient(&redis.Options{
		Addr:     redisURI,
		Password: "",
		DB:       0,
	})
	if err := redisClient.Ping(context.Background()).Err(); err != nil {
		logger.Errorln(err)
		return
	}

	userRepo := user.MakeMySQLRepository(db)
	postRepo := post.MakeMongoRepository(client.Database("postsRepo").Collection("postsRepo"))
	sessManager := session.MakeSessionsManager(logger, redisClient)

	userHandler := handlers.UserHandler{
		Logger:      logger,
		UserRepo:    userRepo,
		SessManager: sessManager,
	}

	postHandler := handlers.PostHandler{
		Logger:   logger,
		PostRepo: postRepo,
	}

	r := mux.NewRouter()
	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/",
		http.FileServer(http.Dir("./static/"))))

	// Users
	r.HandleFunc("/api/register", userHandler.HandleRegister).Methods("POST")
	r.HandleFunc("/api/login", userHandler.HandleLogin).Methods("POST")

	// Posts and comments
	// Create
	r.HandleFunc("/api/posts", postHandler.HandleCreatePost).Methods("POST")
	r.HandleFunc("/api/post/{postID}", postHandler.HandleCreateComment).Methods("POST")

	// Read
	r.HandleFunc("/api/posts/", postHandler.HandleGetPosts).Methods("GET")
	r.HandleFunc("/api/posts/{category}", postHandler.HandleGetPosts).Methods("GET")
	r.HandleFunc("/api/user/{username}", postHandler.HandleGetPosts).Methods("GET")

	// Read + Update
	r.HandleFunc("/api/post/{postID}", postHandler.HandleGetPost).Methods("GET")

	// Update
	r.HandleFunc("/api/post/{postID}/{voteType}vote", postHandler.HandleVote).Methods("GET")

	// Delete
	r.HandleFunc("/api/post/{postID}", postHandler.HandleDeletePost).Methods("DELETE")
	r.HandleFunc("/api/post/{postID}/{commID}", postHandler.HandleDeleteComment).Methods("DELETE")

	// Send index.html if URL not matched before
	r.NotFoundHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		http.ServeFile(w, r, "./static/html/index.html")
	})

	mux := middleware.Auth(logger, sessManager, r)
	mux = middleware.AccessLogger(logger, mux)
	mux = middleware.Panic(logger, mux)

	addr := ":8080"
	logger.Infof("starting server at %v", addr)
	log.Println(http.ListenAndServe(addr, mux))
}

func initLogger() *zap.Logger {
	config := zap.NewDevelopmentConfig()
	config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	zapLogger, err := config.Build()
	if err != nil {
		log.Fatalln(err)
	}
	return zapLogger
}
