package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Country represents a sovereign state
type Country struct {
	ID        uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name      string         `gorm:"not null;unique" json:"name"`
	Code      string         `gorm:"not null;unique" json:"code"` // ISO 3166-1 alpha-2
	Currency  string         `json:"currency"`
	IsActive  bool           `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// City represents a major urban area within a country or state
type City struct {
	ID        uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name      string         `gorm:"not null" json:"name"`
	State     string         `json:"state"`
	CountryID uuid.UUID      `gorm:"type:uuid;not null" json:"country_id"`
	Country   *Country       `gorm:"foreignKey:CountryID" json:"country,omitempty"`
	IsActive  bool           `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// Geofence represents a virtual geographic boundary
type Geofence struct {
	ID          uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name        string         `json:"name"`
	EntityType  string         `gorm:"not null" json:"entity_type"` // Building, Dumpsite, Zone
	EntityID    uuid.UUID      `gorm:"type:uuid;not null;index" json:"entity_id"`
	GeoType     string         `gorm:"default:'CIRCLE'" json:"geo_type"` // CIRCLE, POLYGON
	Coordinates string         `gorm:"type:text" json:"coordinates"`     // JSON array of [lat,lng] for polygons
	CenterLat   float64        `json:"center_lat"`                       // For circles or centroid
	CenterLng   float64        `json:"center_lng"`
	Radius      float64        `json:"radius"` // In meters for circles
	IsActive    bool           `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// PointOfInterest represents a specific coordinate point linked to an entity
type PointOfInterest struct {
	ID         uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name       string         `json:"name"`
	Type       string         `gorm:"not null" json:"type"` // ENTRANCE, BIN, GATE, PARKING
	EntityID   uuid.UUID      `gorm:"type:uuid;not null;index" json:"entity_id"`
	EntityType string         `gorm:"not null" json:"entity_type"` // Building, Dumpsite
	Latitude   float64        `gorm:"not null" json:"latitude"`
	Longitude  float64        `gorm:"not null" json:"longitude"`
	IsActive   bool           `gorm:"default:true" json:"is_active"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}

// Area represents a district/neighborhood within a city (e.g., Victoria Island, Lekki)
type Area struct {
	ID        uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name      string         `gorm:"not null" json:"name"`
	CityID    uuid.UUID      `gorm:"type:uuid;not null" json:"city_id"`
	City      *City          `gorm:"foreignKey:CityID" json:"city,omitempty"`
	IsActive  bool           `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// Street represents a street within an area (e.g., Kofo Abayomi Street)
type Street struct {
	ID        uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name      string         `gorm:"not null" json:"name"`
	AreaID    uuid.UUID      `gorm:"type:uuid;not null" json:"area_id"`
	Area      *Area          `gorm:"foreignKey:AreaID" json:"area,omitempty"`
	IsActive  bool           `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// BuildingNumber represents a house/plot number on a street (e.g., "67A", "Plot 5")
type BuildingNumber struct {
	ID        uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Number    string         `gorm:"not null" json:"number"` // "67A", "Plot 5", "No 12B"
	StreetID  uuid.UUID      `gorm:"type:uuid;not null" json:"street_id"`
	Street    *Street        `gorm:"foreignKey:StreetID" json:"street,omitempty"`
	IsActive  bool           `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Country) TableName() string         { return "countries" }
func (City) TableName() string            { return "cities" }
func (Area) TableName() string            { return "areas" }
func (Street) TableName() string          { return "streets" }
func (BuildingNumber) TableName() string  { return "building_numbers" }
func (Geofence) TableName() string        { return "geofences" }
func (PointOfInterest) TableName() string { return "points_of_interest" }
