package controllers

import (
	"context"
	"net/http"
	"time"

	"cloud.google.com/go/firestore"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"google.golang.org/api/iterator"

	firebaseapp "TheList/firebase"
	"TheList/models"
)

const itemsSub = "grocery_items"

// POST /groups/:group_id/items
type CreateItemInput struct {
	Name          string `json:"name" binding:"required"`
	Quantity      int    `json:"quantity" binding:"required"`
	Unit          string `json:"unit"`
	AddedByUserID string `json:"added_by_userId" binding:"required"`
}

func CreateItem(c *gin.Context) {
	groupID := c.Param("group_id")
	var in CreateItemInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	db := firebaseapp.Client()
	ctx := context.Background()

	item := models.GroceryItem{
		ID:            uuid.New().String(),
		Name:          in.Name,
		Quantity:      in.Quantity,
		Unit:          in.Unit,
		Status:        "pending",
		DateAdded:     time.Now(),
		DateOrdered:   nil,
		AddedByUserID: in.AddedByUserID,
	}

	if _, err := db.Collection(groupsCol).Doc(groupID).
		Collection(itemsSub).Doc(item.ID).Set(ctx, item); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create item"})
		return
	}
	c.JSON(http.StatusCreated, item)
}

// GET /groups/:group_id/items
func ListGroupItems(c *gin.Context) {
	groupID := c.Param("group_id")
	db := firebaseapp.Client()
	ctx := context.Background()

	iter := db.Collection(groupsCol).Doc(groupID).
		Collection(itemsSub).OrderBy("date_added", firestore.Desc).Documents(ctx)
	defer iter.Stop()

	var items []models.GroceryItem
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list items"})
			return
		}
		var it models.GroceryItem
		if err := doc.DataTo(&it); err == nil {
			items = append(items, it)
		}
	}
	c.JSON(http.StatusOK, items)
}

// PUT /groups/:group_id/items/:item_id
type UpdateItemInput struct {
	Name        *string    `json:"name,omitempty"`
	Quantity    *int       `json:"quantity,omitempty"`
	Unit        *string    `json:"unit,omitempty"`
	Status      *string    `json:"status,omitempty"`       // pending/ordered/bought
	DateOrdered *time.Time `json:"date_ordered,omitempty"` // set when ordered
}

func UpdateItem(c *gin.Context) {
	groupID := c.Param("group_id")
	itemID := c.Param("item_id")

	var in UpdateItemInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	db := firebaseapp.Client()
	ctx := context.Background()

	updates := []firestore.Update{}
	if in.Name != nil {
		updates = append(updates, firestore.Update{Path: "name", Value: *in.Name})
	}
	if in.Quantity != nil {
		updates = append(updates, firestore.Update{Path: "quantity", Value: *in.Quantity})
	}
	if in.Unit != nil {
		updates = append(updates, firestore.Update{Path: "unit", Value: *in.Unit})
	}
	if in.Status != nil {
		updates = append(updates, firestore.Update{Path: "status", Value: *in.Status})
	}
	if in.DateOrdered != nil {
		updates = append(updates, firestore.Update{Path: "date_ordered", Value: *in.DateOrdered})
	}

	if len(updates) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no fields to update"})
		return
	}

	_, err := db.Collection(groupsCol).Doc(groupID).
		Collection(itemsSub).Doc(itemID).Update(ctx, updates)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update item"})
		return
	}
	c.Status(http.StatusNoContent)
}

// DELETE /groups/:group_id/items/:item_id
func DeleteItem(c *gin.Context) {
	groupID := c.Param("group_id")
	itemID := c.Param("item_id")

	db := firebaseapp.Client()
	ctx := context.Background()

	if _, err := db.Collection(groupsCol).Doc(groupID).
		Collection(itemsSub).Doc(itemID).Delete(ctx); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete item"})
		return
	}
	c.Status(http.StatusNoContent)
}
