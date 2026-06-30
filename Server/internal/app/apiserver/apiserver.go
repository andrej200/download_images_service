package apiserver

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/andrej200/GoProject/internal/app/store/mongostore"
	"github.com/gorilla/sessions"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Start ...
func Start(config *Config, sigChan chan os.Signal) error {

	cli, err := newDB(config.DatabaseURL)

	if err != nil {
		return err
	}

	// defer close(cli)

	store := mongostore.New(cli)
	// salt := securecookie.GenerateRandomKey(64)
	// fmt.Println("Secure cookies: ", salt)
	// sessionStore := sessions.NewCookieStore(salt)
	sessionStore := sessions.NewCookieStore([]byte(config.SessionKey))
	srv := newServer(store, sessionStore)

	// headersOk := handlers.AllowedHeaders([]string{"Content-Type", "X-Requested-With", "Origin"})
	// originsOk := handlers.AllowedOrigins([]string{os.Getenv("*")})
	// methodsOk := handlers.AllowedMethods([]string{"GET", "HEAD", "POST", "PUT", "OPTIONS"})

	go func() {
		<-sigChan
		// поймали один из
		// s.Store.Close()
		close(cli)
		os.Exit(0)
	}()

	return http.ListenAndServe(config.BindAddr, srv)
}

// newDB ...
func newDB(databaseURL string) (*mongo.Client, error) {
	ctx := context.TODO()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(databaseURL))
	if err != nil {
		return nil, err
	}

	err = client.Ping(ctx, nil)
	if err != nil {
		return nil, err
	}

	fmt.Println("Connected to MongoDB!")

	return client, nil
}

// close ...
func close(cli *mongo.Client) {
	ctx := context.TODO()

	err := cli.Disconnect(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Connection to MongoDB closed.")
}
