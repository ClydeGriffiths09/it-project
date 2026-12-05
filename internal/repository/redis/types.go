package redis

import redisclient "github.com/redis/go-redis/v9"

type SessionRepository struct{ client *redisclient.Client }
