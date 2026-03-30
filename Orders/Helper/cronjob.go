package helper

import (
	service "GC1P3/Service"
	"context"
	"fmt"
	"time"

	"github.com/robfig/cron/v3"
)

func CronJobforOrders(serv service.Orderservice) {
	c := cron.New()

	_, err := c.AddFunc("@every 1m", func() {
		fmt.Println("Cron Job Started: Fetching Fulfilled Orders...")

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		orders, err := serv.GetFufiledOrders(ctx)
		if err != nil {
			fmt.Println("Cron Error:", err)
			return
		}

		fmt.Printf("Cron Job Success: Found %d fulfilled orders\n", len(orders))
	})

	if err != nil {
		fmt.Println("Error scheduling cron:", err)
	}

	c.Start()
}
