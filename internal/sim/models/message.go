package models

import "time"

type Message struct {
	ObjectID string
	TS       time.Time // TODO: Do Skew
	Lat, Lon float64   // TODO: Apply noise
	Speed    float64
	Heading  float64
	Seq      uint64
}

type Truth struct {
	ObjectID string
	TS       time.Time
	Lat, Lon float64
	Speed    float64
	Heading  float64
	Seq      uint64
	Mode     string
}
