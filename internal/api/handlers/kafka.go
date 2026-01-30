package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog"

	"github.com/datasync/internal/repository"
	"github.com/datasync/pkg/config"

	"github.com/IBM/sarama"
)

// KafkaHandler handles Kafka monitoring requests.
type KafkaHandler struct {
	config *config.Config
	logger zerolog.Logger
}

// NewKafkaHandler creates a new Kafka handler.
func NewKafkaHandler(cfg *config.Config, db *repository.DB) *KafkaHandler {
	return &KafkaHandler{
		config: cfg,
		logger: db.Logger().With().Str("component", "kafka_handler").Logger(),
	}
}

// TopicInfo represents information about a Kafka topic.
type TopicInfo struct {
	Name       string `json:"name"`
	Partitions int    `json:"partitions"`
	Messages   int64  `json:"messages"` // Approximate message count (high watermark - low watermark)
}

// TopicDetails represents detailed information about a Kafka topic.
type TopicDetails struct {
	Name              string              `json:"name"`
	Partitions        []PartitionInfo     `json:"partitions"`
	TotalMessages     int64               `json:"total_messages"`
	ConsumerGroups    []string            `json:"consumer_groups,omitempty"`
	ReplicationFactor int                 `json:"replication_factor"`
	Config            map[string]string   `json:"config,omitempty"`
}

// PartitionInfo represents information about a partition.
type PartitionInfo struct {
	ID          int32 `json:"id"`
	Leader      int32 `json:"leader"`
	LowOffset   int64 `json:"low_offset"`
	HighOffset  int64 `json:"high_offset"`
	MessageCount int64 `json:"message_count"`
}

// KafkaMessage represents a message from a Kafka topic.
type KafkaMessage struct {
	Partition int32             `json:"partition"`
	Offset    int64             `json:"offset"`
	Key       string            `json:"key,omitempty"`
	Value     interface{}       `json:"value"`
	Timestamp time.Time         `json:"timestamp"`
	Headers   map[string]string `json:"headers,omitempty"`
}

// ClusterHealth represents Kafka cluster health status.
type ClusterHealth struct {
	Status       string   `json:"status"` // online, degraded, offline
	Brokers      int      `json:"brokers"`
	BrokerIDs    []int32  `json:"broker_ids"`
	TopicCount   int      `json:"topic_count"`
	Controller   int32    `json:"controller"`
	ErrorMessage string   `json:"error_message,omitempty"`
}

// getKafkaClient creates a Kafka admin client.
func (h *KafkaHandler) getKafkaClient() (sarama.Client, error) {
	cfg := sarama.NewConfig()
	cfg.Version = sarama.V2_6_0_0
	cfg.Admin.Timeout = 10 * time.Second
	cfg.Net.DialTimeout = 5 * time.Second
	cfg.Net.ReadTimeout = 5 * time.Second
	cfg.Net.WriteTimeout = 5 * time.Second

	brokers := h.config.Kafka.BootstrapServers
	if len(brokers) == 0 || brokers[0] == "" {
		brokers = []string{"localhost:9092"}
	}

	return sarama.NewClient(brokers, cfg)
}

// ListTopics returns all Kafka topics with message counts.
// @Summary List Kafka topics
// @Description Get all Kafka topics with partition and message counts
// @Tags Kafka
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param prefix query string false "Filter topics by prefix (e.g., '400stream')"
// @Success 200 {object} map[string]interface{}
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/kafka/topics [get]
func (h *KafkaHandler) ListTopics(c *fiber.Ctx) error {
	prefix := c.Query("prefix", "")

	client, err := h.getKafkaClient()
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to connect to Kafka")
		return InternalError(c, fmt.Sprintf("Failed to connect to Kafka: %s", err.Error()))
	}
	defer client.Close()

	topics, err := client.Topics()
	if err != nil {
		return InternalError(c, fmt.Sprintf("Failed to list topics: %s", err.Error()))
	}

	var topicInfos []TopicInfo
	for _, topic := range topics {
		// Skip internal topics unless specifically requested
		if strings.HasPrefix(topic, "_") && prefix == "" {
			continue
		}

		// Filter by prefix if specified
		if prefix != "" && !strings.HasPrefix(topic, prefix) {
			continue
		}

		partitions, err := client.Partitions(topic)
		if err != nil {
			h.logger.Warn().Err(err).Str("topic", topic).Msg("Failed to get partitions")
			continue
		}

		var totalMessages int64
		for _, partition := range partitions {
			oldest, err := client.GetOffset(topic, partition, sarama.OffsetOldest)
			if err != nil {
				continue
			}
			newest, err := client.GetOffset(topic, partition, sarama.OffsetNewest)
			if err != nil {
				continue
			}
			totalMessages += newest - oldest
		}

		topicInfos = append(topicInfos, TopicInfo{
			Name:       topic,
			Partitions: len(partitions),
			Messages:   totalMessages,
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    topicInfos,
		"total":   len(topicInfos),
	})
}

// GetTopic returns detailed information about a specific topic.
// @Summary Get Kafka topic details
// @Description Get detailed information about a specific Kafka topic
// @Tags Kafka
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param name path string true "Topic name"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/kafka/topics/{name} [get]
func (h *KafkaHandler) GetTopic(c *fiber.Ctx) error {
	topicName := c.Params("name")
	if topicName == "" {
		return BadRequest(c, "Topic name is required")
	}

	client, err := h.getKafkaClient()
	if err != nil {
		return InternalError(c, fmt.Sprintf("Failed to connect to Kafka: %s", err.Error()))
	}
	defer client.Close()

	// Check if topic exists
	topics, err := client.Topics()
	if err != nil {
		return InternalError(c, fmt.Sprintf("Failed to list topics: %s", err.Error()))
	}

	found := false
	for _, t := range topics {
		if t == topicName {
			found = true
			break
		}
	}
	if !found {
		return NotFound(c, "Topic not found")
	}

	partitions, err := client.Partitions(topicName)
	if err != nil {
		return InternalError(c, fmt.Sprintf("Failed to get partitions: %s", err.Error()))
	}

	var partitionInfos []PartitionInfo
	var totalMessages int64

	for _, partitionID := range partitions {
		oldest, _ := client.GetOffset(topicName, partitionID, sarama.OffsetOldest)
		newest, _ := client.GetOffset(topicName, partitionID, sarama.OffsetNewest)
		messageCount := newest - oldest
		totalMessages += messageCount

		leader, _ := client.Leader(topicName, partitionID)
		leaderID := int32(-1)
		if leader != nil {
			leaderID = leader.ID()
		}

		partitionInfos = append(partitionInfos, PartitionInfo{
			ID:           partitionID,
			Leader:       leaderID,
			LowOffset:    oldest,
			HighOffset:   newest,
			MessageCount: messageCount,
		})
	}

	details := TopicDetails{
		Name:          topicName,
		Partitions:    partitionInfos,
		TotalMessages: totalMessages,
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    details,
	})
}

// GetTopicMessages returns sample messages from a topic.
// @Summary Get Kafka topic messages
// @Description Get sample messages from a Kafka topic (last N messages)
// @Tags Kafka
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param name path string true "Topic name"
// @Param limit query int false "Number of messages to fetch" default(10)
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/kafka/topics/{name}/messages [get]
func (h *KafkaHandler) GetTopicMessages(c *fiber.Ctx) error {
	topicName := c.Params("name")
	if topicName == "" {
		return BadRequest(c, "Topic name is required")
	}

	limit := c.QueryInt("limit", 10)
	if limit > 100 {
		limit = 100
	}

	cfg := sarama.NewConfig()
	cfg.Version = sarama.V2_6_0_0
	cfg.Consumer.Return.Errors = true
	cfg.Consumer.Offsets.Initial = sarama.OffsetNewest

	brokers := h.config.Kafka.BootstrapServers
	if len(brokers) == 0 || brokers[0] == "" {
		brokers = []string{"localhost:9092"}
	}

	consumer, err := sarama.NewConsumer(brokers, cfg)
	if err != nil {
		return InternalError(c, fmt.Sprintf("Failed to create consumer: %s", err.Error()))
	}
	defer consumer.Close()

	partitions, err := consumer.Partitions(topicName)
	if err != nil {
		return NotFound(c, "Topic not found")
	}

	var messages []KafkaMessage
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Get messages from each partition
	for _, partition := range partitions {
		// Get newest offset
		client, err := h.getKafkaClient()
		if err != nil {
			continue
		}

		newestOffset, err := client.GetOffset(topicName, partition, sarama.OffsetNewest)
		client.Close()
		if err != nil || newestOffset <= 0 {
			continue
		}

		// Calculate start offset
		startOffset := newestOffset - int64(limit)
		if startOffset < 0 {
			startOffset = 0
		}

		pc, err := consumer.ConsumePartition(topicName, partition, startOffset)
		if err != nil {
			h.logger.Warn().Err(err).Int32("partition", partition).Msg("Failed to consume partition")
			continue
		}

		// Read messages with timeout
		msgCount := 0
	ReadLoop:
		for msgCount < limit {
			select {
			case msg := <-pc.Messages():
				if msg == nil {
					break ReadLoop
				}

				// Try to parse value as JSON
				var value interface{}
				if err := json.Unmarshal(msg.Value, &value); err != nil {
					value = string(msg.Value)
				}

				// Parse headers
				headers := make(map[string]string)
				for _, h := range msg.Headers {
					headers[string(h.Key)] = string(h.Value)
				}

				messages = append(messages, KafkaMessage{
					Partition: msg.Partition,
					Offset:    msg.Offset,
					Key:       string(msg.Key),
					Value:     value,
					Timestamp: msg.Timestamp,
					Headers:   headers,
				})
				msgCount++

			case <-ctx.Done():
				break ReadLoop
			}
		}

		pc.Close()
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    messages,
		"total":   len(messages),
	})
}

// GetHealth returns Kafka cluster health status.
// @Summary Get Kafka cluster health
// @Description Get Kafka cluster health and connectivity status
// @Tags Kafka
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/kafka/health [get]
func (h *KafkaHandler) GetHealth(c *fiber.Ctx) error {
	client, err := h.getKafkaClient()
	if err != nil {
		return c.JSON(fiber.Map{
			"success": true,
			"data": ClusterHealth{
				Status:       "offline",
				ErrorMessage: err.Error(),
			},
		})
	}
	defer client.Close()

	brokers := client.Brokers()
	brokerIDs := make([]int32, len(brokers))
	for i, b := range brokers {
		brokerIDs[i] = b.ID()
	}

	topics, _ := client.Topics()

	// Get controller
	controller, _ := client.Controller()
	controllerID := int32(-1)
	if controller != nil {
		controllerID = controller.ID()
	}

	status := "online"
	if len(brokers) == 0 {
		status = "offline"
	}

	health := ClusterHealth{
		Status:     status,
		Brokers:    len(brokers),
		BrokerIDs:  brokerIDs,
		TopicCount: len(topics),
		Controller: controllerID,
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    health,
	})
}
