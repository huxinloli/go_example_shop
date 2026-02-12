package main

import (
	stock "example_shop/kitex_gen/example/shop/stock/stockservice"
	"log"
	"net"

	"github.com/cloudwego/kitex/server"
)

func main() {
	//由于之前的商品服务和 API 服务分别占用了 8888 和 8889 端口
	addr, err := net.ResolveTCPAddr("tcp", "127.0.0.1:8890")
	if err != nil {
		return
	}
	svr := stock.NewServer(new(StockServiceImpl), server.WithServiceAddr(addr))

	err = svr.Run()

	if err != nil {
		log.Println(err.Error())
	}
}
