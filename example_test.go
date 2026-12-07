package yuque_test

import (
	"context"
	"fmt"
	"log"
	"os"

	yuque "github.com/flc1125/go-yuque"
)

func ExampleDocService_List() {
	client, err := yuque.NewClient(os.Getenv("YUQUE_TOKEN"))
	if err != nil {
		log.Fatal(err)
	}

	repo := yuque.RepoBySlug("team", "handbook")
	page, _, err := client.Docs.List(context.Background(), repo, &yuque.ListDocsOptions{Limit: new(20)})
	if err != nil {
		log.Fatal(err)
	}
	for _, doc := range page.Items {
		fmt.Println(doc.ID, doc.Title)
	}
}
