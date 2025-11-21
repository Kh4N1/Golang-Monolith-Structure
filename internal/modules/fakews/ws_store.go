package fakews

import (
	"time"

	"github.com/google/uuid"
	ws "my-monolith/internal/platform/websocket"
	"gorm.io/gorm"
)

// WSStore handles WebSocket database operations
type WSStore struct {
	db *gorm.DB
}

// NewWSStore creates a new WebSocket store
func NewWSStore(db *gorm.DB) *WSStore {
	return &WSStore{db: db}
}

// ============================================================================
// Message Storage
// ============================================================================

// SaveMessage stores a message in the database (WITH TRANSACTION)
func (s *WSStore) SaveMessage(msg *ws.Message, room *string) error {
	if msg.From == nil {
		return nil // Skip messages without sender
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

		if err := tx.Create(storedMsg).Error; err != nil {
			return err
		}
		return nil
	})
}

// GetRoomHistory retrieves message history for a room (READ-ONLY)
func (s *WSStore) GetRoomHistory(room string, limit int) ([]*StoredMessage, error) {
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

// GetPrivateHistory retrieves private message history between two users (READ-ONLY)
func (s *WSStore) GetPrivateHistory(userID1, userID2 uuid.UUID, limit int) ([]*StoredMessage, error) {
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

// GetUserMessages retrieves all messages from a user (READ-ONLY)
func (s *WSStore) GetUserMessages(userID uuid.UUID, limit int) ([]*StoredMessage, error) {
	var messages []*StoredMessage

	if err := s.db.
		Where("from_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Find(&messages).Error; err != nil {
		return nil, err
	}

	return messages, nil
}

// DeleteOldMessages deletes messages older than retention period (WITH TRANSACTION)
func (s *WSStore) DeleteOldMessages(retentionPeriod time.Duration) (int64, error) {
	cutoffTime := time.Now().Add(-retentionPeriod)

	var result *gorm.DB
	err := s.db.Transaction(func(tx *gorm.DB) error {
		result = tx.Where("created_at < ?", cutoffTime).Delete(&StoredMessage{})
		return result.Error
	})

	if err != nil {
		return 0, err
	}

	return result.RowsAffected, nil
}

// CountMessages counts total messages (READ-ONLY)
func (s *WSStore) CountMessages() (int64, error) {
	var count int64
	if err := s.db.Model(&StoredMessage{}).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

// CountRoomMessages counts messages in a room (READ-ONLY)
func (s *WSStore) CountRoomMessages(room string) (int64, error) {
	var count int64
	if err := s.db.Model(&StoredMessage{}).Where("room = ?", room).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

// ============================================================================
// Connection Logging
// ============================================================================

// LogConnection logs a connection/disconnection event (WITH TRANSACTION)
func (s *WSStore) LogConnection(client *ws.Client, action string) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if action == "connect" {
			// Create new log entry
			log := &ConnectionLog{
				ID:        uuid.New(),
				UserID:    client.UserID,
				SessionID: client.SessionID,
				Action:    action,
				IPAddress: client.IPAddress,
				UserAgent: client.UserAgent,
				CreatedAt: time.Now(),
			}
			if err := tx.Create(log).Error; err != nil {
				return err
			}
		} else if action == "disconnect" {
			// Update existing log entry
			now := time.Now()
			if err := tx.Model(&ConnectionLog{}).
				Where("user_id = ? AND session_id = ? AND disconnect_at IS NULL", client.UserID, client.SessionID).
				Update("disconnect_at", now).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// GetUserConnectionLogs retrieves connection logs for a user (READ-ONLY)
func (s *WSStore) GetUserConnectionLogs(userID uuid.UUID, limit int) ([]*ConnectionLog, error) {
	var logs []*ConnectionLog

	if err := s.db.
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Find(&logs).Error; err != nil {
		return nil, err
	}

	return logs, nil
}

// GetActiveConnections retrieves currently active connections (READ-ONLY)
func (s *WSStore) GetActiveConnections() ([]*ConnectionLog, error) {
	var logs []*ConnectionLog

	if err := s.db.
		Where("disconnect_at IS NULL").
		Order("created_at DESC").
		Find(&logs).Error; err != nil {
		return nil, err
	}

	return logs, nil
}

// CountActiveConnections counts currently active connections (READ-ONLY)
func (s *WSStore) CountActiveConnections() (int64, error) {
	var count int64
	if err := s.db.Model(&ConnectionLog{}).
		Where("disconnect_at IS NULL").
		Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

// DeleteOldConnectionLogs deletes old connection logs (WITH TRANSACTION)
func (s *WSStore) DeleteOldConnectionLogs(retentionPeriod time.Duration) (int64, error) {
	cutoffTime := time.Now().Add(-retentionPeriod)

	var result *gorm.DB
	err := s.db.Transaction(func(tx *gorm.DB) error {
		result = tx.Where("created_at < ?", cutoffTime).Delete(&ConnectionLog{})
		return result.Error
	})

	if err != nil {
		return 0, err
	}

	return result.RowsAffected, nil
}

// ============================================================================
// Statistics
// ============================================================================

// GetMessageStats retrieves message statistics (READ-ONLY)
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

// GetConnectionStats retrieves connection statistics (READ-ONLY)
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