package mongostore_test

import (
	"os"
	"testing"
)

var (
	databaseURL string
)

func TestMain(m *testing.M) {
	databaseURL = os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "mongodb+srv://andrej2000:521940Ros@cluster0-wtqvy.azure.mongodb.net/app?retryWrites=true&w=majority"
	}

	os.Exit(m.Run())
}
