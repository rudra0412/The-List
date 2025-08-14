package controllers

import (
	"context"
	"net/http"
	"time"

	_ "cloud.google.com/go/firestore"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"google.golang.org/api/iterator"

	firebaseapp "TheList/firebase"
	"TheList/models"
)

const (
	groupsCol  = "groups"
	membersSub = "members"
)

// POST /groups
type CreateGroupInput struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	CreatedBy   string `json:"created_by" binding:"required"` // userId
}

func CreateGroup(c *gin.Context) {
	var in CreateGroupInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	db := firebaseapp.Client()
	ctx := context.Background()

	group := models.Group{
		ID:          uuid.New().String(),
		Name:        in.Name,
		Description: in.Description,
		CreatedBy:   in.CreatedBy,
		CreatedAt:   time.Now(),
	}

	// Create group
	if _, err := db.Collection(groupsCol).Doc(group.ID).Set(ctx, group); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create group"})
		return
	}

	// Add owner as admin in subcollection
	member := models.Member{
		UserID:   in.CreatedBy,
		Role:     "admin",
		JoinedAt: time.Now(),
	}
	if _, err := db.Collection(groupsCol).Doc(group.ID).
		Collection(membersSub).Doc(in.CreatedBy).Set(ctx, member); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to add owner as member"})
		return
	}

	c.JSON(http.StatusCreated, group)
}

// POST /groups/:group_id/members
type AddMemberInput struct {
	UserID string `json:"user_id" binding:"required"`
	Role   string `json:"role"` // default "member"
}

func AddMember(c *gin.Context) {
	groupID := c.Param("group_id")
	var in AddMemberInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if in.Role == "" {
		in.Role = "member"
	}

	db := firebaseapp.Client()
	ctx := context.Background()

	m := models.Member{
		UserID:   in.UserID,
		Role:     in.Role,
		JoinedAt: time.Now(),
	}
	if _, err := db.Collection(groupsCol).Doc(groupID).
		Collection(membersSub).Doc(in.UserID).Set(ctx, m); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to add member"})
		return
	}
	c.JSON(http.StatusCreated, m)
}

// DELETE /groups/:group_id/members/:user_id
func RemoveMember(c *gin.Context) {
	groupID := c.Param("group_id")
	userID := c.Param("user_id")

	db := firebaseapp.Client()
	ctx := context.Background()

	if _, err := db.Collection(groupsCol).Doc(groupID).
		Collection(membersSub).Doc(userID).Delete(ctx); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to remove member"})
		return
	}
	c.Status(http.StatusNoContent)
}

// GET /users/:user_id/groups
func GetUserGroups(c *gin.Context) {
	userID := c.Param("user_id")
	db := firebaseapp.Client()
	ctx := context.Background()

	// Scan all groups where members subcollection contains userID (NoSQL way: query subcollection group-wise)
	// Firestore can query collection group with a collection group query:
	iter := db.CollectionGroup(membersSub).Where("user_id", "==", userID).Documents(ctx)
	defer iter.Stop()

	var groups []models.Group
	for {
		mdoc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query memberships"})
			return
		}
		// parent: /groups/{groupId}/members/{userId}
		groupRef := mdoc.Ref.Parent.Parent // groups/{groupId}
		if groupRef == nil {
			continue
		}
		gdoc, err := groupRef.Get(ctx)
		if err == nil && gdoc.Exists() {
			var g models.Group
			if err := gdoc.DataTo(&g); err == nil {
				groups = append(groups, g)
			}
		}
	}
	c.JSON(http.StatusOK, groups)
}
