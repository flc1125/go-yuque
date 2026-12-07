package yuque_test

import (
	"context"
	"fmt"
	"log"

	"github.com/flc1125/go-yuque"
)

func ExampleUserService_Me() {
	client, err := yuque.NewClient("your-token")
	if err != nil {
		log.Fatal(err)
	}

	user, _, err := client.Users.Me(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(user.Login)
}
