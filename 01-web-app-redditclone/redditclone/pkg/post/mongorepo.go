package post

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/google/uuid"
	"github.com/pkg/errors"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type PostMongoRepository struct {
	Collection *mongo.Collection
	Mu         sync.Mutex
}

func MakeMongoRepository(collection *mongo.Collection) *PostMongoRepository {
	return &PostMongoRepository{
		Collection: collection,
		Mu:         sync.Mutex{},
	}
}

// CreatePost adds post to database and fills postID in Post.
func (repo *PostMongoRepository) CreatePost(p *Post) error {
	if p == nil {
		return errors.New("CreatePost: post is nil")
	}

	res, err := repo.Collection.InsertOne(context.Background(), p)
	if err != nil {
		return errors.Wrap(err, "repo.Collection.InsertOne")
	}

	p.ID = res.InsertedID.(primitive.ObjectID).Hex()
	return nil
}

func (repo *PostMongoRepository) CreateComment(postID string, comm Comment) (*Post, error) {
	postObjID, err := primitive.ObjectIDFromHex(postID)
	if err != nil {
		return nil, errors.Wrap(err, "primitive.ObjectIDFromHex")
	}

	comm.ID = uuid.New().String()
	update := bson.M{
		"$push": bson.M{"comments": comm},
	}

	p := &Post{}
	err = repo.Collection.FindOneAndUpdate(
		context.Background(),
		bson.M{"_id": postObjID},
		update,
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(p)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) ||
			strings.Contains(err.Error(), mongo.ErrNoDocuments.Error()) {
			return nil, ErrNotFound
		}
		return nil, errors.Wrap(err, "repo.Collection.FindOneAndUpdate")
	}

	return p, nil
}

// GetPosts returns posts sorted by (Score DESC, len(Comments) DESC, Created DESC).
func (repo *PostMongoRepository) GetPosts(author, category string) ([]Post, error) {
	filter := bson.M{}
	if author != "" {
		filter["author.username"] = author
	}
	if category != "" {
		filter["category"] = category
	}

	findOptions := options.Find()
	findOptions.SetSort(bson.D{
		bson.E{Key: "score", Value: -1},
		bson.E{Key: "comments", Value: -1},
		bson.E{Key: "created", Value: -1},
	})

	cur, err := repo.Collection.Find(context.Background(), filter, findOptions)
	if err != nil {
		return nil, errors.Wrap(err, "repo.Collection.Find")
	}

	posts := make([]Post, 0)
	if err := cur.All(context.Background(), &posts); err != nil {
		return nil, errors.Wrap(err, "repo.Collection.Find.All")
	}

	return posts, nil
}

// GetPost retrieves a post by ID.
func (repo *PostMongoRepository) GetPost(postID string) (*Post, error) {
	postObjID, err := primitive.ObjectIDFromHex(postID)
	if err != nil {
		return nil, errors.Wrap(err, fmt.Sprintf("primitive.ObjectIDFromHex(%s)", postID))
	}

	filter := bson.M{"_id": postObjID}
	update := bson.M{"$inc": bson.M{"views": 1}}
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)

	p := &Post{}
	err = repo.Collection.FindOneAndUpdate(context.Background(), filter, update, opts).Decode(p)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) ||
			strings.Contains(err.Error(), mongo.ErrNoDocuments.Error()) {
			return nil, ErrNotFound
		}
		return nil, errors.Wrap(err, "repo.Collection.FindOneAndUpdate")
	}

	return p, nil
}

func (repo *PostMongoRepository) Vote(userID, postID string, voteScore int) (*Post, error) {
	postObjID, err := primitive.ObjectIDFromHex(postID)
	if err != nil {
		return nil, errors.Wrap(err, "primitive.ObjectIDFromHex")
	}

	repo.Mu.Lock()
	defer repo.Mu.Unlock()

	filter := bson.M{"_id": postObjID}
	p := &Post{}
	err = repo.Collection.FindOne(context.Background(), filter).Decode(p)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) ||
			strings.Contains(err.Error(), mongo.ErrNoDocuments.Error()) {
			return nil, ErrNotFound
		}
		return nil, errors.Wrap(err, "repo.Collection.FindOne")
	}

	isUserAlreadyVoted := false
	for i, vote := range p.Votes {
		if vote.UserID != userID {
			continue
		}
		isUserAlreadyVoted = true
		p.Score -= vote.Vote
		if voteScore == 0 {
			// User wants to remove vote
			p.Votes = append(p.Votes[:i], p.Votes[i+1:]...)
			break
		}
		// User wants to change vote
		p.Score += voteScore
		p.Votes[i].Vote = voteScore
		break
	}
	if !isUserAlreadyVoted {
		p.Score += voteScore
		p.Votes = append(p.Votes, Vote{UserID: userID, Vote: voteScore})
	}

	if len(p.Votes) == 0 {
		p.UpvotePercentage = 0
	} else {
		upvotes := float32(len(p.Votes)+p.Score) / 2
		p.UpvotePercentage = 100 * upvotes / float32(len(p.Votes))
	}

	update := bson.M{"$set": bson.M{
		"votes":            p.Votes,
		"score":            p.Score,
		"upvotepercentage": p.UpvotePercentage,
	}}

	_, err = repo.Collection.UpdateOne(context.Background(), filter, update)
	if err != nil {
		return nil, errors.Wrap(err, "repo.Collection.UpdateOne")
	}

	return p, nil
}

func (repo *PostMongoRepository) DeletePost(postID, authorID string) error {
	postObjID, err := primitive.ObjectIDFromHex(postID)
	if err != nil {
		return errors.Wrap(err, "primitive.ObjectIDFromHex")
	}

	filter := bson.M{"_id": postObjID, "author.id": authorID}
	result, err := repo.Collection.DeleteOne(context.Background(), filter)

	switch {
	case result == nil || err != nil:
		return errors.Wrap(err, "repo.Collection.DeleteOne")
	case result.DeletedCount == 0:
		return ErrNotFound
	}

	return nil
}

func (repo *PostMongoRepository) DeleteComment(postID, commID, authorID string) (*Post, error) {
	postObjID, err := primitive.ObjectIDFromHex(postID)
	if err != nil {
		return nil, errors.Wrap(err, "primitive.ObjectIDFromHex")
	}

	repo.Mu.Lock()
	defer repo.Mu.Unlock()

	p := &Post{}
	filter := bson.M{"_id": postObjID}
	err = repo.Collection.FindOne(context.Background(), filter).Decode(p)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) ||
			strings.Contains(err.Error(), mongo.ErrNoDocuments.Error()) {
			return nil, ErrNotFound
		}
		return nil, errors.Wrap(err, "repo.Collection.FindOne")
	}

	isCommentFound := false
	for i, comm := range p.Comments {
		if comm.ID != commID {
			continue
		}
		if comm.Author.ID != authorID {
			return nil, ErrNotAuthor
		}
		p.Comments = append(p.Comments[:i], p.Comments[i+1:]...)
		isCommentFound = true
		break
	}
	if !isCommentFound {
		return nil, ErrNotFound
	}

	update := bson.M{"$set": bson.M{"comments": p.Comments}}
	_, err = repo.Collection.UpdateOne(context.Background(), filter, update)
	if err != nil {
		return nil, errors.Wrap(err, "repo.Collection.UpdateOne")
	}

	return p, nil
}
