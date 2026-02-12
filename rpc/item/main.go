package main

import (
	item "example_shop/kitex_gen/example/shop/item/itemservice"
	"log"
)

// 为 ItemServiceImpl 补充了库存服务的客户端，我们需要初始化后才能使用
func main() {
	itemServiceImpl := new(ItemServiceImpl)
	stockClient, err := NewStockClient("0.0.0.0:8890")
	if err != nil {
		log.Fatal(err)
	}
	itemServiceImpl.stockCli = stockClient

	svr := item.NewServer(itemServiceImpl)

	err = svr.Run()

	if err != nil {
		log.Println(err.Error())
	}
}
