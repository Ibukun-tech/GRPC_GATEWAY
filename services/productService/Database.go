package main

import (
	"log"
	"time"
)

type Product struct {
	Id          int64
	Name        string
	Description string
	Price       float64
	Stock       int64
	Created_At  time.Time
}
type InProductDb []Product

func IntializeProductDb() InProductDb {

	var databse InProductDb
	log.Println("The Database is intialized")
	return databse
}
