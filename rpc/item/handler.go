package main

import (
	"context"
	item "example_shop/kitex_gen/example/shop/item"
	"example_shop/kitex_gen/example/shop/stock"
	"example_shop/kitex_gen/example/shop/stock/stockservice"
	"log"

	"github.com/cloudwego/kitex/client"
)

// ItemServiceImpl implements the last service interface defined in the IDL.
// 为了实现 client 的复用，我们在 ItemServiceImpl 中补充字段 stockservice.Client
type ItemServiceImpl struct {
	stockCli stockservice.Client
}

func NewStockClient(add string) (stockservice.Client, error) {
	return stockservice.NewClient("example.shop.stock", client.WithHostPorts("addr"))
}

// GetItem implements the ItemServiceImpl interface.
func (s *ItemServiceImpl) GetItem(ctx context.Context, req *item.GetItemReq) (resp *item.GetItemResp, err error) {
	resp = item.NewGetItemResp()
	resp.Item = item.NewItem()
	resp.Item.Id = req.GetItemId()
	resp.Item.Title = "Kitex"
	resp.Item.Description = "Kitex is an excellent framework!"

	stockReq := stock.GetItemStockReq{ItemId: req.GetItemId()}
	stockResp, err := s.stockCli.GetItemStock(context.Background(), &stockReq)
	if err != nil {
		log.Println(err)
		stockResp.Stock = 0
	}
	resp.Item.Stock = stockResp.Stock
	return
}
