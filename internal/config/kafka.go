package config

import (
	"fmt"
)

type KafkaConfig struct {
	DefaultTopics           []string
	TopicsCount             int
	Host                    string
	ConsumerGroup           string
	PartitionAssignStrategy string
	NumPartitions           int
}

func NewKafkaConfig() *KafkaConfig {
	strategy := "range"
	count := 2
	topics := []string{}
	for id := range count {
		t := fmt.Sprintf("%s_topic_%d", strategy, id)
		topics = append(topics, t)
	}
	return &KafkaConfig{
		DefaultTopics:           topics,
		PartitionAssignStrategy: strategy,
		Host:                    "localhost",
		ConsumerGroup:           "local_cg",
		NumPartitions:           4,
	}
}
