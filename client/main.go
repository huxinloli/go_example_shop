package main

import (
	"context"
	"example_shop/kitex_gen/example/shop/item"
	"example_shop/kitex_gen/example/shop/item/itemservice"
	"log"
	"time"

	"github.com/cloudwego/kitex/client"
	"github.com/cloudwego/kitex/client/callopt"
)

func main() {
	client, err := itemservice.NewClient("example.shop.item", client.WithHostPorts("0.0.0.0:8888"))
	if err != nil {
		return
	}
	for {
		req := item.NewGetItemReq()
		req.ItemId = 1024
		resp, err := client.GetItem(context.Background(), req, callopt.WithRPCTimeout(3*time.Second))
		if err != nil {
			log.Fatal(err)
		}
		log.Println(resp)
	}
}
