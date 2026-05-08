package service

import (
	"context"
	"errors"
	"log"
	"sync" //sync for managing concurrent access to subscribers
	"time"

	"match-me/backend/internal/domain"
	"match-me/backend/internal/repository"
)

type ChatService struct {
	chatRepo          *repository.ChatRepository
	msgRepo           *repository.MessageRepository
	connRepo          *repository.ConnectionRepository
	subscribers       map[int]map[chan domain.Message]struct{}
	typingSubscribers map[int]map[chan TypingEvent]struct{}
	onlineUsers       map[int]time.Time
	mu                sync.RWMutex
}

type TypingEvent struct {
	ChatID   int
	UserID   int
	IsTyping bool
}

func NewChatService(
	chatRepo *repository.ChatRepository,
	msgRepo *repository.MessageRepository,
	connRepo *repository.ConnectionRepository,
) *ChatService {

	return &ChatService{
		chatRepo:          chatRepo,
		msgRepo:           msgRepo,
		connRepo:          connRepo,
		subscribers:       make(map[int]map[chan domain.Message]struct{}),
		typingSubscribers: make(map[int]map[chan TypingEvent]struct{}),
		onlineUsers:       make(map[int]time.Time),
	}
}

func (s *ChatService) GetChats(
	ctx context.Context,
	userID int,
) ([]domain.Chat, error) {

	return s.chatRepo.GetUserChats(ctx, userID)
}

func (s *ChatService) GetMessages(
	ctx context.Context,
	userID int,
	chatID int,
	limit int,
	offset int,
) ([]domain.Message, error) {

	if !s.chatRepo.IsParticipant(ctx, chatID, userID) {
		return nil, errors.New("chat not found")
	}

	return s.msgRepo.GetMessages(ctx, chatID, limit, offset)
}

func (s *ChatService) GetOrCreateChat(
	ctx context.Context,
	userID int,
	targetUserID int,
) (*domain.Chat, error) {
	if !s.connRepo.AreConnected(ctx, userID, targetUserID) {
		return nil, errors.New("users are not connected")
	}

	return s.chatRepo.GetOrCreate(ctx, userID, targetUserID)
}

func (s *ChatService) MarkChatRead(
	ctx context.Context,
	userID int,
	chatID int,
) error {
	if !s.chatRepo.IsParticipant(ctx, chatID, userID) {
		return errors.New("chat not found")
	}

	return s.msgRepo.MarkChatRead(ctx, chatID, userID)
}

func (s *ChatService) SendMessage(
	ctx context.Context,
	senderID int,
	targetUserID int,
	content string,
) (*domain.Message, error) {

	connected := s.connRepo.AreConnected(ctx, senderID, targetUserID)

	if !connected {
		return nil, errors.New("Users are not connected")
	}

	chat, err := s.chatRepo.GetOrCreate(ctx, senderID, targetUserID)
	if err != nil {
		return nil, err
	}

	msg := &domain.Message{
		ChatID:   chat.ID,
		SenderID: senderID,
		Content:  content,
	}

	if err := s.msgRepo.Create(ctx, msg); err != nil {
		return nil, err
	}

	s.publish(*msg)

	log.Println("PUBLISH CHAT:", msg.ChatID)

	return msg, nil
}

func (s *ChatService) SubscribeMessages( //subscription determines what exactly client wants to recieve, websocket connection is just a channel
	ctx context.Context,
	userID int,
	chatID int,
) (<-chan domain.Message, error) {
	if !s.chatRepo.IsParticipant(ctx, chatID, userID) {
		return nil, errors.New("chat not found")
	}

	ch := make(chan domain.Message, 8) //buffered channel to prevent blocking

	s.mu.Lock() //lock to safely access subscribers map
	if s.subscribers[chatID] == nil {
		s.subscribers[chatID] = make(map[chan domain.Message]struct{})
	}
	s.subscribers[chatID][ch] = struct{}{}
	s.mu.Unlock()

	go func() { //when client disconnects and subscription is closed we need to remove channel
		<-ctx.Done()

		log.Println("USER OFFLINE:", userID)

		s.mu.Lock()
		delete(s.subscribers[chatID], ch)

		if len(s.subscribers[chatID]) == 0 {
			delete(s.subscribers, chatID)
		}

		s.mu.Unlock()

		close(ch)
	}()

	log.Println("SUBSCRIBED TO CHAT:", chatID)
	log.Println("TOTAL SUBS NOW:", len(s.subscribers[chatID]))

	return ch, nil
}

func (s *ChatService) SendTyping(
	ctx context.Context,
	userID int,
	targetUserID int,
	isTyping bool,
) (*TypingEvent, error) {
	if !s.connRepo.AreConnected(ctx, userID, targetUserID) {
		return nil, errors.New("Users are not connected")
	}

	chat, err := s.chatRepo.GetOrCreate(ctx, userID, targetUserID)
	if err != nil {
		return nil, errors.New("Chat not found")
	}

	event := TypingEvent{
		ChatID:   chat.ID,
		UserID:   userID,
		IsTyping: isTyping,
	}

	s.publishTyping(event)

	return &event, nil
}

func (s *ChatService) SubscribeTyping(
	ctx context.Context,
	userID int,
	chatID int,
) (<-chan TypingEvent, error) {
	if !s.chatRepo.IsParticipant(ctx, chatID, userID) {
		return nil, errors.New("chat not found")
	}

	ch := make(chan TypingEvent, 8)

	s.mu.Lock()
	if s.typingSubscribers[chatID] == nil {
		s.typingSubscribers[chatID] = make(map[chan TypingEvent]struct{})
	}
	s.typingSubscribers[chatID][ch] = struct{}{}
	s.mu.Unlock()

	go func() {
		<-ctx.Done()
		s.mu.Lock()
		delete(s.typingSubscribers[chatID], ch)
		if len(s.typingSubscribers[chatID]) == 0 {
			delete(s.typingSubscribers, chatID)
		}
		s.mu.Unlock()
		close(ch)
	}()

	return ch, nil
}

func (s *ChatService) publish(msg domain.Message) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for ch := range s.subscribers[msg.ChatID] {
		select { //if I want to always deliver message I should remove select
		case ch <- msg:
		}
	}

	subs := s.subscribers[msg.ChatID]

	if subs == nil {
		log.Println("NO SUBSCRIBERS FOR CHAT:", msg.ChatID)
	}

	log.Println("PUBLISH CHAT:", msg.ChatID)
	log.Println("SUBSCRIBERS COUNT:", len(subs))
}

func (s *ChatService) publishTyping(event TypingEvent) {
	s.mu.RLock() //lock for reading subscribers map, allows concurrent reads but blocks writes
	defer s.mu.RUnlock()

	for ch := range s.typingSubscribers[event.ChatID] {
		select { //send event to channel, if channel is full we skip to avoid blocking
		case ch <- event:
		default:
		}
	}
}

func (s *ChatService) IsOnline(userID int) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	lastSeen, ok := s.onlineUsers[userID]
	if !ok {
		return false
	}

	return time.Since(lastSeen) < 15*time.Second
}

func (s *ChatService) TouchOnline(userID int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.onlineUsers[userID] = time.Now()
}
