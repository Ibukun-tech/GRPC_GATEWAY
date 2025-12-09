package main

import (
	"log"
	"time"
)

type Users struct {
	Id         int64
	Name       string
	Email      string
	Created_At time.Time
}
type InDb []Users

func IntializeDb() InDb {

	var databse InDb
	log.Println("The Database is intialized")
	return databse
}
