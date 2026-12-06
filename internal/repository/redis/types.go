package redis

import redisclient "github.com/redis/go-redis/v9"

type RedisRepository struct{ client *redisclient.Client }
