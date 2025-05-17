package snowflake

import (
	"dream_cloud_chart/internal/biz"
	"time"

	"github.com/google/wire"

	sf "github.com/bwmarrin/snowflake"
)

// ProviderSet is server providers.
var ProviderSet = wire.NewSet(NewSnowflakeRepo)

type sfNode struct {
	node *sf.Node
}

func NewSnowflakeRepo() biz.SnowflakeRepo {
	return &sfNode{
		node: NewSnowflakeNode(),
	}
}

func (s *sfNode) GenerateOnlyId() int64 {
	return int64(s.node.Generate())
}

func NewSnowflakeNode() *sf.Node {
	var st time.Time
	st, err := time.Parse("2006-01-02", time.Now().Format("2006-01-02"))
	if err != nil {
		panic(err)
	}
	sf.Epoch = st.UnixNano() / 1000000
	node, err := sf.NewNode(1)
	if err != nil {
		panic(err)
	}
	return node
}
