package commands

import (
	"app/services"
	"context"
	"go.laravel.com/console"
	"time"
)

type PushNotifications struct{}

func (*PushNotifications) Name() string { return "notifications:send" }
func (*PushNotifications) Description() string {
	return "Process mobile permission events and agenda reminders"
}
func (*PushNotifications) Run(ctx context.Context, c *console.Console) error {
	ctx, cancel := context.WithTimeout(ctx, 50*time.Second)
	defer cancel()
	return services.RunPushNotifications(ctx)
}
