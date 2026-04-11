package models

import "api-tests-template/internal/managers/advertisement/models"

type AdvertisementsList struct {
	HasNext    bool                   `json:"has_next,omitempty"`
	Items      []models.Advertisement `json:"items,omitempty"`
	NextCursor string                 `json:"next_cursor,omitempty"`
	Total      int                    `json:"total,omitempty"`
}
