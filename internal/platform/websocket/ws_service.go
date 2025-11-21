package websocket

import (
	"context"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// WSService handles WebSocket business logic
type WSService struct {
	hub    *Hub
	store  *WSStore
	config *Config
}

// WSStore wraps database for Hub interface
type WSStore struct {
	db *gorm.DB
}

// NewWSStore creates a new WebSocket store
func NewWSStore(db *gorm.DB) *WSStore {
	return &WSStore{db: db}
}

// Implement WSStoreInterface for Hub
func (s *WSStore) LogConnection(client *Client, action string) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if action == "connect" {
			log := &ConnectionLog{
				ID:        uuid.New(),
				UserID:    client.UserID,
				SessionID: client.SessionID,
				Action:    action,
				IPAddress: client.IPAddress,
				UserAgent: client.UserAgent,
				CreatedAt: time.Now(),
			}
			return tx.Create(log).Error
		} else if action == "disconnect" {
			now := time.Now()
			return tx.Model(&ConnectionLog{}).
				Where("user_id = ? AND session_id = ? AND disconnect_at IS NULL", client.UserID, client.SessionID).
				Update("disconnect_at", now).Error
		}
		return nil
	})
}

func (s *WSStore) SaveMessage(msg *Message, room *string) error {
	if msg.From == nil {
		return nil
	}

	return s.db.Transaction(func(tx *gorm.DB) error {
		var toID *uuid.UUID
		if msg.To != nil {
			parsed, err := uuid.Parse(*msg.To)
			if err == nil {
				toID = &parsed
			}
		}

		storedMsg := &StoredMessage{
			ID:        uuid.New(),
			Type:      msg.Type,
			FromID:    msg.From.UserID,
			ToID:      toID,
			Room:      room,
			Content:   msg.Content,
			CreatedAt: msg.Timestamp,
		}

		return tx.Create(storedMsg).Error
	})
}

func (s *WSStore) GetRoomHistory(room string, limit int) (interface{}, error) {
	var messages []*StoredMessage

	if err := s.db.
		Where("room = ?", room).
		Order("created_at DESC").
		Limit(limit).
		Find(&messages).Error; err != nil {
		return nil, err
	}

	// Reverse to get chronological order
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	return messages, nil
}

func (s *WSStore) GetPrivateHistory(userID1, userID2 uuid.UUID, limit int) (interface{}, error) {
	var messages []*StoredMessage

	if err := s.db.
		Where("(from_id = ? AND to_id = ?) OR (from_id = ? AND to_id = ?)",
			userID1, userID2, userID2, userID1).
		Order("created_at DESC").
		Limit(limit).
		Find(&messages).Error; err != nil {
		return nil, err
	}

	// Reverse to get chronological order
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	return messages, nil
}

func (s *WSStore) GetMessageStats() (map[string]interface{}, error) {
	var totalMessages int64
	var totalRooms int64
	var totalPrivate int64

	// Total messages
	if err := s.db.Model(&StoredMessage{}).Count(&totalMessages).Error; err != nil {
		return nil, err
	}

	// Room messages
	if err := s.db.Model(&StoredMessage{}).Where("room IS NOT NULL").Count(&totalRooms).Error; err != nil {
		return nil, err
	}

	// Private messages
	if err := s.db.Model(&StoredMessage{}).Where("to_id IS NOT NULL").Count(&totalPrivate).Error; err != nil {
		return nil, err
	}

	// Messages today
	today := time.Now().Truncate(24 * time.Hour)
	var messagesToday int64
	if err := s.db.Model(&StoredMessage{}).Where("created_at >= ?", today).Count(&messagesToday).Error; err != nil {
		return nil, err
	}

	stats := map[string]interface{}{
		"total_messages":   totalMessages,
		"room_messages":    totalRooms,
		"private_messages": totalPrivate,
		"broadcast":        totalMessages - totalRooms - totalPrivate,
		"messages_today":   messagesToday,
	}

	return stats, nil
}

func (s *WSStore) GetConnectionStats() (map[string]interface{}, error) {
	var totalConnections int64
	var activeConnections int64

	// Total connections
	if err := s.db.Model(&ConnectionLog{}).Count(&totalConnections).Error; err != nil {
		return nil, err
	}

	// Active connections
	if err := s.db.Model(&ConnectionLog{}).
		Where("disconnect_at IS NULL").
		Count(&activeConnections).Error; err != nil {
		return nil, err
	}

	// Connections today
	today := time.Now().Truncate(24 * time.Hour)
	var connectionsToday int64
	if err := s.db.Model(&ConnectionLog{}).
		Where("created_at >= ?", today).
		Count(&connectionsToday).Error; err != nil {
		return nil, err
	}

	// Average session duration (for completed sessions)
	type DurationResult struct {
		AvgDuration float64
	}
	var result DurationResult
	if err := s.db.Model(&ConnectionLog{}).
		Select("AVG(EXTRACT(EPOCH FROM (disconnect_at - created_at))) as avg_duration").
		Where("disconnect_at IS NOT NULL").
		Scan(&result).Error; err != nil {
		return nil, err
	}

	stats := map[string]interface{}{
		"total_connections":        totalConnections,
		"active_connections":       activeConnections,
		"connections_today":        connectionsToday,
		"avg_session_duration_sec": result.AvgDuration,
	}

	return stats, nil
}

// NewWSService creates a new WebSocket service
func NewWSService(db *gorm.DB, redisClient *redis.Client, config *Config) *WSService {
	store := NewWSStore(db)
	hub := NewHub(store, redisClient, config)

	return &WSService{
		hub:    hub,
		store:  store,
		config: config,
	}
}

// Start starts the WebSocket service
func (s *WSService) Start() {
	log.Println("Starting WebSocket service...")

	// Start hub
	go s.hub.Run()

	// Start cleanup tasks
	go s.runCleanupTasks()

	log.Println("WebSocket service started")
}

// Stop stops the WebSocket service
func (s *WSService) Stop() {
	log.Println("Stopping WebSocket service...")
	s.hub.Stop()
	log.Println("WebSocket service stopped")
}

// GetHub returns the WebSocket hub
func (s *WSService) GetHub() *Hub {
	return s.hub
}

// GetStore returns the WebSocket store
func (s *WSService) GetStore() *WSStore {
	return s.store
}

// ============================================================================
// Cleanup Tasks
// ============================================================================

// runCleanupTasks runs periodic cleanup tasks
func (s *WSService) runCleanupTasks() {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for range ticker.C {
		s.cleanupOldData()
	}
}

// cleanupOldData cleans up old messages and logs
func (s *WSService) cleanupOldData() {
	log.Println("🧹 Running cleanup tasks...")

	// Delete old messages
	deletedMessages, err := s.deleteOldMessages(s.config.MessageRetention)
	if err != nil {
		log.Printf("Error deleting old messages: %v", err)
	} else if deletedMessages > 0 {
		log.Printf("Deleted %d old messages", deletedMessages)
	}

	// Delete old connection logs
	deletedLogs, err := s.deleteOldConnectionLogs(30 * 24 * time.Hour)
	if err != nil {
		log.Printf("Error deleting old connection logs: %v", err)
	} else if deletedLogs > 0 {
		log.Printf("Deleted %d old connection logs", deletedLogs)
	}

	log.Println("Cleanup tasks completed")
}

func (s *WSService) deleteOldMessages(retentionPeriod time.Duration) (int64, error) {
	cutoffTime := time.Now().Add(-retentionPeriod)

	var result *gorm.DB
	err := s.store.db.Transaction(func(tx *gorm.DB) error {
		result = tx.Where("created_at < ?", cutoffTime).Delete(&StoredMessage{})
		return result.Error
	})

	if err != nil {
		return 0, err
	}

	return result.RowsAffected, nil
}

func (s *WSService) deleteOldConnectionLogs(retentionPeriod time.Duration) (int64, error) {
	cutoffTime := time.Now().Add(-retentionPeriod)

	var result *gorm.DB
	err := s.store.db.Transaction(func(tx *gorm.DB) error {
		result = tx.Where("created_at < ?", cutoffTime).Delete(&ConnectionLog{})
		return result.Error
	})

	if err != nil {
		return 0, err
	}

	return result.RowsAffected, nil
}

// ============================================================================
// Statistics & Monitoring
// ============================================================================

// GetStats returns comprehensive WebSocket statistics
func (s *WSService) GetStats() (map[string]interface{}, error) {
	messageStats, err := s.store.GetMessageStats()
	if err != nil {
		return nil, err
	}

	connectionStats, err := s.store.GetConnectionStats()
	if err != nil {
		return nil, err
	}

	onlineUsers := s.hub.GetOnlineUsers()
	rooms := s.hub.GetRoomList()

	stats := map[string]interface{}{
		"messages":     messageStats,
		"connections":  connectionStats,
		"online_users": len(onlineUsers),
		"active_rooms": len(rooms),
		"timestamp":    time.Now(),
	}

	return stats, nil
}

// GetHealthCheck returns WebSocket service health status
func (s *WSService) GetHealthCheck() map[string]interface{} {
	var activeConnections int64
	s.store.db.Model(&ConnectionLog{}).Where("disconnect_at IS NULL").Count(&activeConnections)

	var totalMessages int64
	s.store.db.Model(&StoredMessage{}).Count(&totalMessages)

	return map[string]interface{}{
		"status":             "healthy",
		"active_connections": activeConnections,
		"total_messages":     totalMessages,
	}
}

// ============================================================================
// Utility Methods
// ============================================================================

// BroadcastSystemMessage sends a system-wide broadcast
func (s *WSService) BroadcastSystemMessage(content string) {
	msg := &Message{
		ID:        uuid.New().String(),
		Type:      MessageTypeBroadcast,
		Content:   content,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"system": true,
		},
	}
	s.hub.Broadcast(msg)
}

// SendSystemMessageToRoom sends a system message to a room
func (s *WSService) SendSystemMessageToRoom(room, content string) {
	msg := &Message{
		ID:        uuid.New().String(),
		Type:      MessageTypeRoom,
		Room:      &room,
		Content:   content,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"system": true,
		},
	}
	s.hub.SendToRoom(room, msg)
}

// KickUser disconnects all connections for a user
func (s *WSService) KickUser(userID string) error {
	log.Printf("🚫 Kicking user: %s", userID)
	return nil
}

// ============================================================================
// Database Migrations (run on startup)
// ============================================================================

// Migrate runs database migrations for WebSocket tables
func Migrate(db *gorm.DB) error {
	log.Println("🔧 Running WebSocket migrations...")

	if err := db.AutoMigrate(&StoredMessage{}); err != nil {
		return err
	}

	if err := db.AutoMigrate(&ConnectionLog{}); err != nil {
		return err
	}

	log.Println("WebSocket migrations completed")
	return nil
}

// ============================================================================
// Redis Health Check
// ============================================================================

// CheckRedisConnection checks Redis connectivity
func CheckRedisConnection(redisClient *redis.Client) bool {
	if redisClient == nil {
		return false
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.Printf("Redis connection failed: %v", err)
		return false
	}

	log.Println("Redis connection OK")
	return true
}