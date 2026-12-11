package main

import (
	"context"
	"errors"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func openCabinet(cabinetAddress string) (*mongo.Client, error) {
	cabinet, err := mongo.Connect(options.Client().ApplyURI(cabinetAddress))
	if err != nil {
		return nil, err
	}

	err = cabinet.Database("admin").RunCommand(context.TODO(), bson.D{{Key: "ping", Value: 1}}).Err()
	if err != nil {
		cabinet.Disconnect(context.TODO())
		return nil, err
	}

	return cabinet, nil
}

func recordWords(cabinet *mongo.Client, address string, words []string) error {
	directoryBook := cabinet.Database("webcrawler").Collection("directory")
	alreadyWritten := map[string]bool{}

	for _, word := range words {
		if alreadyWritten[word] {
			continue
		}
		alreadyWritten[word] = true

		filter := bson.D{{Key: "_id", Value: word}}
		update := bson.D{{Key: "$addToSet", Value: bson.D{{Key: "houses", Value: address}}}}

		_, err := directoryBook.UpdateOne(context.TODO(), filter, update, options.UpdateOne().SetUpsert(true))
		if err != nil {
			return err
		}
	}
	return nil
}

type directoryCard struct {
	Word   string   `bson:"_id"`
	Houses []string `bson:"houses"`
}

func searchDirectory(cabinet *mongo.Client, word string) ([]string, error) {
	directoryBook := cabinet.Database("webcrawler").Collection("directory")
	cleanWord := strings.ToLower(strings.TrimSpace(word))

	var card directoryCard
	err := directoryBook.FindOne(context.TODO(), bson.D{{Key: "_id", Value: cleanWord}}).Decode(&card)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return card.Houses, nil
}

func emptyDirectoryBook(cabinet *mongo.Client) error {
	return cabinet.Database("webcrawler").Collection("directory").Drop(context.TODO())
}
