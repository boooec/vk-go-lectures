package post

import (
	"redditclone/pkg/user"
	"reflect"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

const (
	title       = "Title"
	text        = "Text"
	commentText = "CommentText"
)

func TestPost(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	defer mt.Close()

	testCreatePost(t, mt)
	testCreateComment(t, mt)
	testGetPosts(t, mt)
	testGetPost(t, mt)
	testVote(t, mt)
	testDeletePost(t, mt)
	testDeleteComment(t, mt)
}

func testCreatePost(t *testing.T, mt *mtest.T) {
	{
		repo := MakeMongoRepository(mt.Coll)
		err := repo.CreatePost(nil)
		assert.NotNil(t, err)
	}

	mt.Run("valid", func(mt *mtest.T) {
		repo := MakeMongoRepository(mt.Coll)
		mt.AddMockResponses(mtest.CreateSuccessResponse())
		p := &Post{Title: title, Text: text}
		err := repo.CreatePost(p)
		assert.Nil(t, err)
		assert.NotEmpty(t, p.ID, "")
		assert.Equal(t, p.Text, text)
		assert.Equal(t, p.Title, title)
	})

	mt.Run("InsertOne returns error", func(mt *mtest.T) {
		repo := MakeMongoRepository(mt.Coll)
		mt.AddMockResponses(bson.D{{Key: "ok", Value: 0}})
		err := repo.CreatePost(&Post{})
		assert.Error(t, err)
	})
}

func testCreateComment(t *testing.T, mt *mtest.T) {
	{
		repo := MakeMongoRepository(mt.Coll)
		_, err := repo.CreateComment("", Comment{})
		assert.Error(t, err)
	}

	mt.Run("valid", func(mt *mtest.T) {
		repo := MakeMongoRepository(mt.Coll)
		comm := Comment{Text: commentText}
		p := Post{ID: primitive.NewObjectID().Hex(), Title: title, Text: text}

		mt.AddMockResponses(bson.D{
			{Key: "ok", Value: 1},
			{Key: "value", Value: bson.D{
				{Key: "_id", Value: p.ID},
				{Key: "title", Value: p.Title},
				{Key: "text", Value: p.Text},
				{Key: "comments", Value: bson.A{
					bson.D{
						{Key: "text", Value: comm.Text},
						{Key: "created", Value: time.Now()},
					},
				}},
			}},
		})

		updatedPost, err := repo.CreateComment(p.ID, comm)
		assert.Nil(t, err)
		assert.Equal(t, p.ID, updatedPost.ID)
		assert.Equal(t, p.Title, updatedPost.Title)
		assert.Equal(t, p.Text, updatedPost.Text)
		assert.NotEmpty(t, updatedPost.Comments)
		assert.NotEmpty(t, updatedPost.Comments[0].Created)
		assert.Equal(t, updatedPost.Comments[0].Text, commentText)
	})

	mt.Run("not found error", func(mt *mtest.T) {
		repo := MakeMongoRepository(mt.Coll)
		mt.AddMockResponses(mtest.CreateWriteErrorsResponse(mtest.WriteError{
			Index:   1,
			Code:    11000,
			Message: mongo.ErrNoDocuments.Error(),
		}))
		_, err := repo.CreateComment(primitive.NewObjectID().Hex(), Comment{})
		assert.ErrorIs(t, err, ErrNotFound)
	})

	mt.Run("FindOneAndUpdate error", func(mt *mtest.T) {
		repo := MakeMongoRepository(mt.Coll)
		mt.AddMockResponses(bson.D{{Key: "ok", Value: 0}})
		_, err := repo.CreateComment(primitive.NewObjectID().Hex(), Comment{})
		assert.Error(t, err)
	})
}

func testGetPosts(t *testing.T, mt *mtest.T) {
	mt.Run("valid by author", func(mt *mtest.T) {
		repo := MakeMongoRepository(mt.Coll)
		id1 := primitive.NewObjectID().Hex()
		id2 := primitive.NewObjectID().Hex()
		author := user.User{Username: "ivan"}

		first := mtest.CreateCursorResponse(1, "foo.bar", mtest.FirstBatch, bson.D{
			{Key: "_id", Value: id1},
			{Key: "author", Value: author},
		})
		second := mtest.CreateCursorResponse(1, "foo.bar", mtest.NextBatch, bson.D{
			{Key: "_id", Value: id2},
			{Key: "author", Value: author},
		})
		resp := mtest.CreateCursorResponse(0, "foo.bar", mtest.NextBatch)
		mt.AddMockResponses(first, second, resp)

		posts, err := repo.GetPosts(author.Username, "")
		assert.Nil(t, err)

		expected := []Post{
			{ID: id1, Author: author},
			{ID: id2, Author: author},
		}
		assert.Equal(t, len(expected), len(posts))
		for i := 0; i < len(posts); i++ {
			assert.Equal(t, expected[i].ID, posts[i].ID)
			assert.Equal(t, expected[i].Author, posts[i].Author)
		}
	})

	mt.Run("valid by category", func(mt *mtest.T) {
		repo := MakeMongoRepository(mt.Coll)
		id1 := primitive.NewObjectID().Hex()
		id2 := primitive.NewObjectID().Hex()
		category := "music"

		first := mtest.CreateCursorResponse(1, "foo.bar", mtest.FirstBatch, bson.D{
			{Key: "_id", Value: id1},
			{Key: "category", Value: category},
		})
		second := mtest.CreateCursorResponse(1, "foo.bar", mtest.NextBatch, bson.D{
			{Key: "_id", Value: id2},
			{Key: "category", Value: category},
		})
		resp := mtest.CreateCursorResponse(0, "foo.bar", mtest.NextBatch)
		mt.AddMockResponses(first, second, resp)

		posts, err := repo.GetPosts("", category)
		assert.Nil(t, err)

		expected := []Post{
			{ID: id1, Category: category},
			{ID: id2, Category: category},
		}
		assert.Equal(t, len(expected), len(posts))
		for i := 0; i < len(posts); i++ {
			assert.Equal(t, expected[i].ID, posts[i].ID)
			assert.Equal(t, expected[i].Author, posts[i].Author)
		}
	})

	mt.Run("Find error", func(mt *mtest.T) {
		repo := MakeMongoRepository(mt.Coll)
		mt.AddMockResponses(bson.D{{Key: "ok", Value: 0}})
		_, err := repo.GetPosts("", "text")
		assert.Error(t, err)
	})

	mt.Run("unparseable Find response", func(mt *mtest.T) {
		repo := MakeMongoRepository(mt.Coll)
		postID := primitive.NewObjectID().Hex()
		category := "music"

		res := mtest.CreateCursorResponse(1, "foo.bar", mtest.FirstBatch, bson.D{
			{Key: "score", Value: "not integer"},
			{Key: "_id", Value: postID},
			{Key: "category", Value: category},
		})
		resp := mtest.CreateCursorResponse(0, "foo.bar", mtest.NextBatch)
		mt.AddMockResponses(res, resp)

		_, err := repo.GetPosts("", category)
		assert.Error(t, err)
	})
}

func testGetPost(t *testing.T, mt *mtest.T) {
	{
		repo := MakeMongoRepository(mt.Coll)
		_, err := repo.GetPost("")
		assert.Error(t, err)
	}

	mt.Run("valid", func(mt *mtest.T) {
		repo := MakeMongoRepository(mt.Coll)
		postID := primitive.NewObjectID().Hex()

		mt.AddMockResponses(bson.D{
			{Key: "ok", Value: 1},
			{Key: "value", Value: bson.D{
				{Key: "_id", Value: postID},
				{Key: "title", Value: title},
			}},
		})

		p, err := repo.GetPost(postID)
		assert.Nil(t, err)
		assert.Equal(t, title, p.Title)
		assert.Equal(t, postID, p.ID)
	})

	mt.Run("not found error", func(mt *mtest.T) {
		repo := MakeMongoRepository(mt.Coll)
		mt.AddMockResponses(mtest.CreateWriteErrorsResponse(mtest.WriteError{
			Index:   1,
			Code:    11000,
			Message: mongo.ErrNoDocuments.Error(),
		}))
		_, err := repo.GetPost(primitive.NewObjectID().Hex())
		assert.ErrorIs(t, err, ErrNotFound)
	})

	mt.Run("FindOneAndUpdate error", func(mt *mtest.T) {
		repo := MakeMongoRepository(mt.Coll)
		mt.AddMockResponses(bson.D{{Key: "ok", Value: 0}})
		_, err := repo.GetPost(primitive.NewObjectID().Hex())
		assert.Error(t, err)
	})
}

func testVote(t *testing.T, mt *mtest.T) {
	{
		repo := MakeMongoRepository(mt.Coll)
		_, err := repo.Vote("", "", 0)
		assert.Error(t, err)
	}

	mt.Run("not found error", func(mt *mtest.T) {
		repo := MakeMongoRepository(mt.Coll)
		mt.AddMockResponses(mtest.CreateWriteErrorsResponse(mtest.WriteError{
			Index:   1,
			Code:    11000,
			Message: mongo.ErrNoDocuments.Error(),
		}))
		_, err := repo.Vote(primitive.NewObjectID().Hex(), primitive.NewObjectID().Hex(), 1)
		assert.ErrorIs(t, err, ErrNotFound)
	})

	mt.Run("FindOne error", func(mt *mtest.T) {
		repo := MakeMongoRepository(mt.Coll)
		mt.AddMockResponses(bson.D{{Key: "ok", Value: 0}})
		_, err := repo.Vote(primitive.NewObjectID().Hex(), primitive.NewObjectID().Hex(), 1)
		assert.Error(t, err)
	})

	mt.Run("UpdateOne error", func(mt *mtest.T) {
		repo := MakeMongoRepository(mt.Coll)
		// Find
		mt.AddMockResponses(mtest.CreateCursorResponse(1, "foo.bar", mtest.FirstBatch, bson.D{
			{Key: "_id", Value: primitive.NewObjectID().Hex()},
			{Key: "title", Value: title},
		}))

		// Update
		mt.AddMockResponses(bson.D{})
		mt.AddMockResponses(bson.D{{Key: "ok", Value: 0}})

		_, err := repo.Vote(primitive.NewObjectID().Hex(), primitive.NewObjectID().Hex(), 0)
		assert.Error(t, err)
	})

	mt.Run("valid upvote", func(mt *mtest.T) {
		repo := MakeMongoRepository(mt.Coll)
		postID := primitive.NewObjectID().Hex()
		userID := primitive.NewObjectID().Hex()

		// Find
		mt.AddMockResponses(mtest.CreateCursorResponse(1, "foo.bar", mtest.FirstBatch, bson.D{
			{Key: "_id", Value: postID},
			{Key: "title", Value: title},
			{Key: "votes", Value: make([]Vote, 0)},
		}))

		// Update
		mt.AddMockResponses(bson.D{})
		mt.AddMockResponses(bson.D{
			{Key: "ok", Value: 1},
			{Key: "value", Value: bson.D{
				{Key: "_id", Value: postID},
				{Key: "title", Value: title},
				{Key: "votes", Value: []Vote{{UserID: userID, Vote: 1}}},
			}},
		})

		expected := &Post{
			ID:               postID,
			Title:            title,
			Votes:            []Vote{{UserID: userID, Vote: 1}},
			Score:            1,
			UpvotePercentage: 100,
		}
		p, err := repo.Vote(userID, postID, 1)

		assert.Nil(t, err)
		assert.Equal(t, expected, p)
		assert.True(t, reflect.DeepEqual(expected, p))
	})

	mt.Run("valid downvote, user voted previously and exist other votes", func(mt *mtest.T) {
		repo := MakeMongoRepository(mt.Coll)
		postID := primitive.NewObjectID().Hex()
		userID1 := primitive.NewObjectID().Hex()
		userID2 := primitive.NewObjectID().Hex()

		// Find
		mt.AddMockResponses(mtest.CreateCursorResponse(1, "foo.bar", mtest.FirstBatch, bson.D{
			{Key: "_id", Value: postID},
			{Key: "title", Value: title},
			{Key: "votes", Value: []Vote{
				{UserID: userID1, Vote: -1},
				{UserID: userID2, Vote: 1},
			}},
			{Key: "score", Value: 0},
			{Key: "upvotePercentage", Value: 50},
		}))

		// Update
		mt.AddMockResponses(bson.D{})
		mt.AddMockResponses(bson.D{
			{Key: "ok", Value: 1},
			{Key: "value", Value: bson.D{
				{Key: "_id", Value: postID},
				{Key: "title", Value: title},
				{Key: "votes", Value: []Vote{
					{UserID: userID1, Vote: -1},
					{UserID: userID2, Vote: -1},
				}},
				{Key: "score", Value: -2},
				{Key: "upvotePercentage", Value: 0},
			}},
		})

		expected := &Post{
			ID:    postID,
			Title: title,
			Votes: []Vote{
				{UserID: userID1, Vote: -1},
				{UserID: userID2, Vote: -1},
			},
			Score:            -2,
			UpvotePercentage: 0,
		}
		p, err := repo.Vote(userID2, postID, -1)

		assert.Nil(t, err)
		assert.Equal(t, expected, p)
		assert.True(t, reflect.DeepEqual(expected, p))
	})

	mt.Run("valid unvote", func(mt *mtest.T) {
		repo := MakeMongoRepository(mt.Coll)
		postID := primitive.NewObjectID().Hex()
		userID := primitive.NewObjectID().Hex()

		// Find
		mt.AddMockResponses(mtest.CreateCursorResponse(1, "foo.bar", mtest.FirstBatch, bson.D{
			{Key: "_id", Value: postID},
			{Key: "title", Value: title},
			{Key: "votes", Value: []Vote{{UserID: userID, Vote: 1}}},
			{Key: "score", Value: 1},
			{Key: "upvotePercentage", Value: 100},
		}))

		// Update
		mt.AddMockResponses(bson.D{})
		mt.AddMockResponses(bson.D{
			{Key: "ok", Value: 1},
			{Key: "value", Value: bson.D{
				{Key: "_id", Value: postID},
				{Key: "title", Value: title},
				{Key: "votes", Value: []Vote{}},
				{Key: "score", Value: 0},
				{Key: "upvotePercentage", Value: 0},
			}},
		})

		expected := &Post{
			ID:               postID,
			Title:            title,
			Votes:            []Vote{},
			Score:            0,
			UpvotePercentage: 0,
		}
		p, err := repo.Vote(userID, postID, 0)

		assert.Nil(t, err)
		assert.Equal(t, expected, p)
		assert.True(t, reflect.DeepEqual(expected, p))
	})
}

func testDeletePost(t *testing.T, mt *mtest.T) {
	{
		repo := MakeMongoRepository(mt.Coll)
		err := repo.DeletePost("", "")
		assert.Error(t, err)
	}

	mt.Run("DeleteOne returns error", func(mt *mtest.T) {
		repo := MakeMongoRepository(mt.Coll)
		mt.AddMockResponses(bson.D{{Key: "ok", Value: 0}})
		err := repo.DeletePost(primitive.NewObjectID().Hex(), primitive.NewObjectID().Hex())
		assert.Error(t, err)
	})

	mt.Run("valid", func(mt *mtest.T) {
		repo := MakeMongoRepository(mt.Coll)
		postID := primitive.NewObjectID().Hex()
		authorID := primitive.NewObjectID().Hex()
		mt.AddMockResponses(bson.D{
			{Key: "ok", Value: 1},
			{Key: "acknowledged", Value: true},
			{Key: "n", Value: 1},
		})
		err := repo.DeletePost(postID, authorID)
		assert.Nil(t, err)
	})

	mt.Run("nothing deleted", func(mt *mtest.T) {
		repo := MakeMongoRepository(mt.Coll)
		postID := primitive.NewObjectID().Hex()
		authorID := primitive.NewObjectID().Hex()
		mt.AddMockResponses(bson.D{
			{Key: "ok", Value: 1},
			{Key: "acknowledged", Value: true},
			{Key: "n", Value: 0},
		})
		err := repo.DeletePost(postID, authorID)
		assert.NotNil(t, err)
	})
}

func testDeleteComment(t *testing.T, mt *mtest.T) {
	{
		repo := MakeMongoRepository(mt.Coll)
		_, err := repo.DeleteComment("", "", "")
		assert.Error(t, err)
	}

	mt.Run("FindOne returns error", func(mt *mtest.T) {
		repo := MakeMongoRepository(mt.Coll)
		mt.AddMockResponses(bson.D{{Key: "ok", Value: 0}})
		_, err := repo.DeleteComment(primitive.NewObjectID().Hex(),
			primitive.NewObjectID().Hex(), primitive.NewObjectID().Hex())
		assert.Error(t, err)
	})

	mt.Run("UpdateOne returns error", func(mt *mtest.T) {
		repo := MakeMongoRepository(mt.Coll)
		postID := primitive.NewObjectID().Hex()
		commID := primitive.NewObjectID().Hex()
		userID := primitive.NewObjectID().Hex()

		mt.AddMockResponses(mtest.CreateCursorResponse(1, "foo.bar", mtest.FirstBatch, bson.D{
			{Key: "_id", Value: postID},
			{Key: "title", Value: title},
			{Key: "comments", Value: []Comment{{ID: commID, Author: user.User{ID: userID}}}},
		}))

		mt.AddMockResponses(bson.D{})
		mt.AddMockResponses(bson.D{
			{Key: "ok", Value: 0},
		})

		_, err := repo.DeleteComment(postID, commID, userID)

		assert.Error(t, err)
	})

	mt.Run("not found error", func(mt *mtest.T) {
		repo := MakeMongoRepository(mt.Coll)
		mt.AddMockResponses(mtest.CreateWriteErrorsResponse(mtest.WriteError{
			Index:   1,
			Code:    11000,
			Message: mongo.ErrNoDocuments.Error(),
		}))
		_, err := repo.DeleteComment(primitive.NewObjectID().Hex(),
			primitive.NewObjectID().Hex(), primitive.NewObjectID().Hex())
		assert.ErrorIs(t, err, ErrNotFound)
	})

	mt.Run("user not comment's author", func(mt *mtest.T) {
		repo := MakeMongoRepository(mt.Coll)
		postID := primitive.NewObjectID().Hex()
		commID := primitive.NewObjectID().Hex()

		// FindOne
		mt.AddMockResponses(mtest.CreateCursorResponse(1, "foo.bar", mtest.FirstBatch, bson.D{
			{Key: "_id", Value: postID},
			{Key: "title", Value: title},
			{Key: "comments", Value: []Comment{
				{ID: commID, Author: user.User{ID: primitive.NewObjectID().Hex()}},
			}},
		}))

		_, err := repo.DeleteComment(postID, commID, primitive.NewObjectID().Hex())
		assert.ErrorIs(t, err, ErrNotAuthor)
	})

	mt.Run("comment not found", func(mt *mtest.T) {
		repo := MakeMongoRepository(mt.Coll)
		ID := primitive.NewObjectID().Hex()

		// FindOne
		mt.AddMockResponses(mtest.CreateCursorResponse(1, "foo.bar", mtest.FirstBatch, bson.D{
			{Key: "_id", Value: ID},
			{Key: "title", Value: title},
			{Key: "comments", Value: []Comment{}},
		}))

		_, err := repo.DeleteComment(ID, ID, ID)
		assert.ErrorIs(t, err, ErrNotFound)
	})

	mt.Run("valid", func(mt *mtest.T) {
		repo := MakeMongoRepository(mt.Coll)
		postID := primitive.NewObjectID().Hex()
		commID1 := primitive.NewObjectID().Hex()
		commID2 := primitive.NewObjectID().Hex()
		userID1 := primitive.NewObjectID().Hex()
		userID2 := primitive.NewObjectID().Hex()

		// FindOne
		mt.AddMockResponses(mtest.CreateCursorResponse(1, "foo.bar", mtest.FirstBatch, bson.D{
			{Key: "_id", Value: postID},
			{Key: "title", Value: title},
			{Key: "comments", Value: []Comment{
				{ID: commID1, Author: user.User{ID: userID1}},
				{ID: commID2, Author: user.User{ID: userID2}},
			}},
		}))

		// UpdateOne
		mt.AddMockResponses(bson.D{})
		mt.AddMockResponses(bson.D{
			{Key: "ok", Value: 1},
			{Key: "value", Value: bson.D{
				{Key: "_id", Value: postID},
				{Key: "title", Value: title},
				{Key: "comments", Value: []Comment{{ID: commID1, Author: user.User{ID: userID1}}}},
			}},
		})

		expected := &Post{
			ID:       postID,
			Title:    title,
			Comments: []Comment{{ID: commID1, Author: user.User{ID: userID1}}},
		}
		p, err := repo.DeleteComment(postID, commID2, userID2)

		assert.Nil(t, err)
		assert.Equal(t, expected, p)
		assert.True(t, reflect.DeepEqual(expected, p))
	})
}
