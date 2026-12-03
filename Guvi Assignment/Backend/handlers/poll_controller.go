package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"guvi-backend/database"
)

// poll optuions one option inside a poll

type PollOption struct {
	ID    string `bson:"id" json:"id"`
	Text  string `bson:"text" json:"text"`
	Votes int    `bson:"votes" json:"votes"`
}

type Poll struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Question  string        `bson:"question" json:"question"`
	Options   []PollOption  `bson:"options" json:"options"`
	CreatedAt time.Time     `bson:"created_at" json:"created_at"`
}

// now get the pollconneection -: and return the collection from Db

func getPollCollection() *mongo.Collection {
	return database.DB.Collection("polls")
}

// createPollHandler handles the creation of a new poll


func CreatePoll(c *gin.Context) {
	var request struct {
		Question string   `json:"question"`
		Options  []string `json:"options"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	request.Question = strings.TrimSpace(request.Question)

	if request.Question == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Question cannot be empty"})
		return
	}

	if len(request.Options) < 2 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Poll must have at least 2 options"})
		return
	}

	options := make([]PollOption, 0, len(request.Options))

	for _, optionText := range request.Options {
		optionText = strings.TrimSpace(optionText)

		if optionText == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Option text cannot be empty"})
			return
		}

		options = append(options, PollOption{
			ID:    bson.NewObjectID().Hex(),
			Text:  optionText,
			Votes: 0,
		})
	}

	poll := Poll{
		ID:        bson.NewObjectID(),
		Question:  request.Question,
		Options:   options,
		CreatedAt: time.Now(),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := getPollCollection().InsertOne(ctx, poll)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create poll"})
		return
	}

	// Invalidate cached poll list
	invalidatePollCache(ctx)

	// Publish new poll event to Redis
	message, err := json.Marshal(gin.H{
		"type": "poll_created",
		"poll": poll,
	})

	if err != nil {
		log.Printf("Failed to marshal poll creation event: %v", err)
	} else {
		publishErr := database.RedisClient.Publish(
			ctx,
			"poll_updates",
			message,
		).Err()

		if publishErr != nil {
			log.Printf("Redis poll creation publish failed: %v", publishErr)
		} else {
			log.Println("New poll event published to Redis")
		}
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Poll created successfully",
		"poll":    poll,
	})
}


// deleting the invalid cache list from redis

func invalidatePollCache(ctx context.Context) {
	// delete
	err := database.RedisClient.Del(ctx, "polls:all").Err()
	if err != nil {
		log.Printf("Redis cache invalidation failed: %v", err)
	} else {
		log.Println("Redis cache invalidated successfully")
	}
}

// Get polls api

func GetAllPolls(c *gin.Context) {
	// check the redis cache first

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cachedData, err := database.RedisClient.Get(ctx, "polls:all").Result()

	// if data found then decode josn

	if err == nil {
		var polls []Poll

		if json.Unmarshal([]byte(cachedData), &polls) == nil {
			// cache hit
			log.Println("Cache hit: Returning polls from Redis")
			c.JSON(http.StatusOK, gin.H{"polls": polls})
			return
		}

		log.Println("redis cache contains invalid json data, fetching from DB")
	} else {
		log.Printf("Cache miss: Fetching polls from MongoDB (error : %v)", err)
	}

	// if not foudn then fetch form DB

	cursor, err := getPollCollection().Find(ctx, bson.M{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch polls"})
		return
	}
	defer cursor.Close(ctx)

	polls := make([]Poll, 0)

	if err = cursor.All(ctx, &polls); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read polls"})
		return
	}

	jsonData, err := json.Marshal(polls)
	if err == nil {
		cacheErr := database.RedisClient.Set(
			ctx,
			"polls:all",
			jsonData,
			5*time.Minute, // Cache expiration time
		).Err()

		if cacheErr != nil {
			log.Printf("Redis cache set failed %v", cacheErr)
		} else {
			log.Println("Cache set: Polls cached in Redis")
		}
	}
	// return the poll to the client
	c.JSON(http.StatusOK, gin.H{"polls": polls})
}

// fetch poll by id
func GetPollByID(c *gin.Context) {
	id := c.Param("id")

	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid poll ID"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	//now searching
	var poll Poll
	err = getPollCollection().FindOne(ctx, bson.M{"_id": objectID}).Decode(&poll)
	if err == mongo.ErrNoDocuments {
		c.JSON(http.StatusNotFound, gin.H{"error": "Poll not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch poll"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"poll": poll})
}

// POST /polls/:id/vote

func VotePoll(c *gin.Context) {
	id := c.Param("id")

	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid poll ID"})
		return
	}

	var request struct {
		OptionID string `json:"option_id"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}
	// if id not found then reject req

	if request.OptionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Option ID is required"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	//now get the poll from selected option

	var poll Poll
	err = getPollCollection().FindOne(
		ctx,
		bson.M{"_id": objectID, "options.id": request.OptionID},
	).Decode(&poll)

	if err == mongo.ErrNoDocuments {
		c.JSON(http.StatusNotFound, gin.H{"error": "Poll or option not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch poll"})
		return

	}

	// increase vote count from the selected option

	optionFound := false

	for i, option := range poll.Options {
		if option.ID == request.OptionID {
			poll.Options[i].Votes++
			optionFound = true
			break
		}
	}

	if !optionFound {
		c.JSON(http.StatusNotFound, gin.H{"error": "Option not found"})
		return
	}

	// update the poll in the database
	_, err = getPollCollection().ReplaceOne(
		ctx,
		bson.M{"_id": objectID},
		poll,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update poll"})
		return
	}
	// Convert updated poll into JSON for WebSocket clients
	// Convert updated poll into JSON
message, err := json.Marshal(gin.H{
    "type": "vote_update",
    "poll": poll,
})

if err != nil {
    log.Printf("Failed to marshal vote update: %v", err)
} else {
    // Publish updated poll to Redis channel
    publishErr := database.RedisClient.Publish(
        ctx,
        "poll_updates",
        message,
    ).Err()

    if publishErr != nil {
        log.Printf("Redis publish failed: %v", publishErr)
    } else {
        log.Println("Vote update published to Redis")
    }
}

	if err != nil {
		log.Printf("Failed to marshal vote update: %v", err)
	} else {
		// Send updated poll to all connected WebSocket clients
		pollHub.broadcast(message)
	}
	invalidatePollCache(ctx)

	c.JSON(http.StatusOK, gin.H{"message": "Vote recorded successfully",
		"poll": poll,
	})

}

// Delete poll by id

func DeletePoll(c *gin.Context) {
	id := c.Param("id")

	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid poll ID"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, err := getPollCollection().DeleteOne(ctx, bson.M{"_id": objectID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete poll"})
		return
	}

	// checking
	if result.DeletedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Poll not found",
		})
		return
	}

	invalidatePollCache(ctx)

	//if pole deletd then resopnse of sucess
	c.JSON(http.StatusOK, gin.H{
		"message": "Poll deleted successfully",
	})
}
