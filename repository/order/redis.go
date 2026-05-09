package order

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/himanshu-1034/go-tut-microservice/internal/model"
	"github.com/redis/go-redis/v9"
)

type RedisRepo struct {
	Client *redis.Client
}

type Page struct {
	Size   uint
	Offset uint64
}

type PageResult struct {
	Orders []model.Order `json:"orders"`
	Cursor uint64        `json:"cursor"`
}

func orderIDKey(id uint64) string {
	return fmt.Sprintf("order:%d", id)
}

var ErrNotExist = errors.New("order does not exist")

func (rdb *RedisRepo) Insert(ctx context.Context, order model.Order) error {
	data, err := json.Marshal(order)

	if err != nil {
		return fmt.Errorf("error marshaling order during insert: %v", err)
	}

	key := orderIDKey(order.OrderID)

	txn := rdb.Client.TxPipeline()

	result := txn.SetNX(ctx, key, string(data), 0)

	if err := result.Err(); err != nil {
		txn.Discard()
		return fmt.Errorf("error inserting order: %v", err)
	}

	if err := txn.SAdd(ctx, "orders", key).Err(); err != nil {
		txn.Discard()
		return fmt.Errorf("failed to add to orders set: %v", err)
	}

	if _, err := txn.Exec(ctx); err != nil {
		txn.Discard()
		return fmt.Errorf("error inserting order: %v", err)
	}

	return nil
}

func (rdb *RedisRepo) FindByID(ctx context.Context, id uint64) (model.Order, error) {
	key := orderIDKey(id)

	value, err := rdb.Client.Get(ctx, key).Result()

	if errors.Is(err, redis.Nil) {
		return model.Order{}, ErrNotExist
	} else if err != nil {
		return model.Order{}, fmt.Errorf("error getting order: %v", err)
	}

	var order model.Order

	err = json.Unmarshal([]byte(value), &order)

	if err != nil {
		return model.Order{}, fmt.Errorf("error unmarshaling order: %v", err)
	}

	return order, nil
}

func (rdb *RedisRepo) DeleteByID(ctx context.Context, id uint64) error {
	key := orderIDKey(id)

	txn := rdb.Client.TxPipeline()
	err := txn.Del(ctx, key).Err()

	if errors.Is(err, redis.Nil) {
		txn.Discard()
		return ErrNotExist
	} else if err != nil {
		txn.Discard()
		return fmt.Errorf("error deleting order: %v", err)
	}

	if txn.SRem(ctx, key).Err() != nil {
		txn.Discard()
		return fmt.Errorf("error deleting order from order set: %v", err)
	}

	if _, err := txn.Exec(ctx); err != nil {
		txn.Discard()
		return fmt.Errorf("error executing order delete transactions: %v", err)
	}

	return nil
}

func (rdb *RedisRepo) UpdateByID(ctx context.Context, order model.Order) error {
	data, err := json.Marshal(order)

	if err != nil {
		return fmt.Errorf("error marshaling order during update: %v", err)
	}

	key := orderIDKey(order.OrderID)

	setErr := rdb.Client.SetXX(ctx, key, string(data), 0).Err()
	if errors.Is(setErr, redis.Nil) {
		return ErrNotExist
	} else if setErr != nil {
		return fmt.Errorf("error updating order: %v", setErr)
	}

	return nil
}

func (rdb *RedisRepo) FindAll(ctx context.Context, page Page) (PageResult, error) {
	res := rdb.Client.SScan(ctx, "orders", page.Offset, "*", int64(page.Size))

	keys, nextCursor, err := res.Result()

	if err != nil {
		return PageResult{}, fmt.Errorf("error getting order keys from database: %v", err)
	}

	if len(keys) == 0 {
		return PageResult{
			Orders: []model.Order{},
		}, nil
	}

	xs, err := rdb.Client.MGet(ctx, keys...).Result()

	if err != nil {
		return PageResult{}, fmt.Errorf("error getting orders from database: %v", err)
	}

	var finalOrders = make([]model.Order, len(xs))

	for _, x := range xs {
		var order model.Order
		err := json.Unmarshal([]byte(x.(string)), &order)

		if err != nil {
			return PageResult{}, fmt.Errorf("error unmarshaling order: %v", err)
		}

		finalOrders = append(finalOrders, order)
	}

	return PageResult{
		Orders: finalOrders,
		Cursor: nextCursor,
	}, nil

}
