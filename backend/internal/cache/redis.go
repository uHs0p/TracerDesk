package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"tracerdesk/backend/internal/domain"

	"github.com/redis/go-redis/v9"
)

type WalletProfileCache struct {
	client *redis.Client
}

func NewWalletProfileCache(redisHost, redisPort string) *WalletProfileCache {
	addr := fmt.Sprintf("%s:%s", redisHost, redisPort)
	client := redis.NewClient(&redis.Options{
		Addr: addr,
	})
	return &WalletProfileCache{client: client}
}

func (c *WalletProfileCache) Ping(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}

func (c *WalletProfileCache) Close() error {
	return c.client.Close()
}

func (c *WalletProfileCache) GetWalletProfile(ctx context.Context, chain, address string) (domain.WalletProfile, bool, error) {
	key := walletProfileKey(chain, address)

	raw, err := c.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return domain.WalletProfile{}, false, nil
	}
	if err != nil {
		return domain.WalletProfile{}, false, err
	}

	var profile domain.WalletProfile
	if err := json.Unmarshal([]byte(raw), &profile); err != nil {
		return domain.WalletProfile{}, false, err
	}
	return profile, true, nil
}

func (c *WalletProfileCache) SetWalletProfile(ctx context.Context, chain, address string, profile domain.WalletProfile, ttl time.Duration) error {
	key := walletProfileKey(chain, address)
	raw, err := json.Marshal(profile)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, key, raw, ttl).Err()
}

func walletProfileKey(chain, address string) string {
	c := strings.ToLower(strings.TrimSpace(chain))
	a := strings.ToLower(strings.TrimSpace(address))
	return fmt.Sprintf("wallet:%s:%s", c, a)
}
