package qdrant

import (
	"context"
	"fmt"
	"strconv"

	qdrant "github.com/qdrant/go-client/qdrant"
)

const collectionName = "resume_vectors"
const vectorDim = 1024 // doubao-embedding 输出 1024 维

// EnsureCollection 确保集合存在
func EnsureCollection(ctx context.Context) error {
	// 先查是否存在
	_, err := CollectionsClient.Get(ctx, &qdrant.GetCollectionInfoRequest{
		CollectionName: collectionName,
	})
	if err == nil {
		return nil // 已存在
	}

	// 不存在则创建
	_, err = CollectionsClient.Create(ctx, &qdrant.CreateCollection{
		CollectionName: collectionName,
		VectorsConfig: &qdrant.VectorsConfig{
			Config: &qdrant.VectorsConfig_Params{
				Params: &qdrant.VectorParams{
					Size:     vectorDim,
					Distance: qdrant.Distance_Cosine,
				},
			},
		},
	})
	if err != nil {
		return fmt.Errorf("创建 Qdrant 集合失败: %v", err)
	}
	fmt.Println("Qdrant 集合 resume_vectors 创建成功")
	return nil
}

// UpsertVector 插入/更新向量
func UpsertVector(ctx context.Context, id int64, vector []float64, payload map[string]string) error {
	f32 := toFloat32(vector)
	_, err := PointsClient.Upsert(ctx, &qdrant.UpsertPoints{
		CollectionName: collectionName,
		Points: []*qdrant.PointStruct{
			{
				Id:      qdrant.NewIDNum(uint64(id)),
				Vectors: qdrant.NewVectors(f32...),
				Payload: toPayload(payload),
			},
		},
	})
	return err
}

// Search 向量搜索
func Search(ctx context.Context, vector []float64, topK int) ([]*qdrant.ScoredPoint, error) {
	f32 := toFloat32(vector)
	resp, err := PointsClient.Search(ctx, &qdrant.SearchPoints{
		CollectionName: collectionName,
		Vector:         f32,
		Limit:          uint64(topK),
		WithPayload:    &qdrant.WithPayloadSelector{SelectorOptions: &qdrant.WithPayloadSelector_Enable{Enable: true}},
	})
	if err != nil {
		return nil, err
	}
	return resp.Result, nil
}

func toFloat32(v []float64) []float32 {
	f32 := make([]float32, len(v))
	for i, val := range v {
		f32[i] = float32(val)
	}
	return f32
}

func toPayload(m map[string]string) map[string]*qdrant.Value {
	p := make(map[string]*qdrant.Value)
	for k, v := range m {
		p[k] = &qdrant.Value{Kind: &qdrant.Value_StringValue{StringValue: v}}
	}
	return p
}

// DeletePoint 删除向量
func DeletePoint(ctx context.Context, id int64) error {
	_, err := PointsClient.Delete(ctx, &qdrant.DeletePoints{
		CollectionName: collectionName,
		Points:         qdrant.NewPointsSelector(qdrant.NewIDNum(uint64(id))),
	})
	return err
}

// IDToInt64 Qdrant ID 转 int64
func IDToInt64(id *qdrant.PointId) int64 {
	if num := id.GetNum(); num != 0 {
		return int64(num)
	}
	// UUID 格式
	if uuid := id.GetUuid(); uuid != "" {
		v, _ := strconv.ParseInt(uuid, 10, 64)
		return v
	}
	return 0
}
