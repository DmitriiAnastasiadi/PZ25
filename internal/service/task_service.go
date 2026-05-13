package service

import (
	"context"
	"encoding/json"
	"log"

	"example.com/pz9-redis-cache/internal/cache"
	"example.com/pz9-redis-cache/internal/config"
	"example.com/pz9-redis-cache/internal/task"
	"github.com/redis/go-redis/v9"
)

type TaskService struct {
	repo  *task.Repo
	redis *redis.Client
	cfg   config.Config
}

func NewTaskService(repo *task.Repo, redisClient *redis.Client, cfg config.Config) *TaskService {
	return &TaskService{repo: repo, redis: redisClient, cfg: cfg}
}

func (s *TaskService) GetTaskByID(ctx context.Context, id int64) (task.Task, error) {
	key := cache.TaskByIDKey(id)

	if s.redis != nil {
		cached, err := s.redis.Get(ctx, key).Result()
		if err == nil {
			var t task.Task
			if err := json.Unmarshal([]byte(cached), &t); err == nil {
				log.Println("cache hit:", key)
				return t, nil
			}
			log.Println("cache decode error:", err)
		} else if err == redis.Nil {
			log.Println("cache miss:", key)
		} else {
			log.Println("redis read error:", err)
		}
	}

	t, err := s.repo.GetByID(id)
	if err != nil {
		return task.Task{}, err
	}

	if s.redis != nil {
		bytes, err := json.Marshal(t)
		if err != nil {
			log.Println("cache encode error:", err)
			return t, nil
		}

		ttl := cache.TTLWithJitter(s.cfg.CacheTTL, s.cfg.CacheTTLJitter)
		if err := s.redis.Set(ctx, key, bytes, ttl).Err(); err != nil {
			log.Println("redis write error:", err)
		} else {
			log.Println("cache set:", key)
		}
	}

	return t, nil
}

func (s *TaskService) GetTasks(ctx context.Context) ([]task.Task, error) {
	key := cache.TasksListKey()

	if s.redis != nil {
		cached, err := s.redis.Get(ctx, key).Result()
		if err == nil {
			var tasks []task.Task
			if err := json.Unmarshal([]byte(cached), &tasks); err == nil {
				log.Println("cache hit:", key)
				return tasks, nil
			}
			log.Println("cache decode error:", err)
		} else if err == redis.Nil {
			log.Println("cache miss:", key)
		} else {
			log.Println("redis read error:", err)
		}
	}

	tasks := s.repo.GetAll()

	if s.redis != nil {
		bytes, err := json.Marshal(tasks)
		if err != nil {
			log.Println("cache encode error:", err)
			return tasks, nil
		}

		ttl := cache.TTLWithJitter(s.cfg.CacheTTL, s.cfg.CacheTTLJitter)
		if err := s.redis.Set(ctx, key, bytes, ttl).Err(); err != nil {
			log.Println("redis write error:", err)
		} else {
			log.Println("cache set:", key)
		}
	}

	return tasks, nil
}

func (s *TaskService) UpdateTask(ctx context.Context, t task.Task) error {
	if err := s.repo.Update(t); err != nil {
		return err
	}

	if s.redis != nil {
		idKey := cache.TaskByIDKey(t.ID)
		listKey := cache.TasksListKey()
		if err := s.redis.Del(ctx, idKey, listKey).Err(); err != nil {
			log.Println("redis delete error:", err)
		} else {
			log.Println("cache invalidated:", idKey, listKey)
		}
	}

	return nil
}

func (s *TaskService) DeleteTask(ctx context.Context, id int64) error {
	if err := s.repo.Delete(id); err != nil {
		return err
	}

	if s.redis != nil {
		idKey := cache.TaskByIDKey(id)
		listKey := cache.TasksListKey()
		if err := s.redis.Del(ctx, idKey, listKey).Err(); err != nil {
			log.Println("redis delete error:", err)
		} else {
			log.Println("cache invalidated:", idKey, listKey)
		}
	}

	return nil
}
