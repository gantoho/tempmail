package storage

import (
	"encoding/json"
	"log"
	"os"
	"path"
	"sync"
	"time"

	"tempmail/internal/models"
)

type Store struct {
	mu          sync.RWMutex
	mailboxes   map[string][]*models.Email
	storageFile string
	saveQueue   chan struct{}
}

func New(storageFile string) *Store {
	s := &Store{
		mailboxes:   make(map[string][]*models.Email),
		storageFile: storageFile,
		saveQueue:   make(chan struct{}, 1),
	}
	return s
}

func (s *Store) ensureDir() {
	dir := path.Dir(s.storageFile)
	if dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			log.Printf("Failed to create storage directory %s: %v", dir, err)
		}
	}
}

func (s *Store) LoadFromFile() {
	s.ensureDir()
	if _, err := os.Stat(s.storageFile); os.IsNotExist(err) {
		return
	}
	data, err := os.ReadFile(s.storageFile)
	if err != nil {
		log.Printf("Failed to load mailboxes from %s: %v", s.storageFile, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := json.Unmarshal(data, &s.mailboxes); err != nil {
		log.Printf("Failed to unmarshal mailboxes from %s: %v", s.storageFile, err)
	}
}

func (s *Store) SaveToFile() {
	select {
	case s.saveQueue <- struct{}{}:
		go func() {
			s.mu.RLock()
			data, err := json.MarshalIndent(s.mailboxes, "", "  ")
			s.mu.RUnlock()
			if err != nil {
				log.Println("Failed to marshal mailboxes:", err)
				<-s.saveQueue
				return
			}
			s.ensureDir()
			if err := os.WriteFile(s.storageFile, data, 0644); err != nil {
				log.Println("Failed to save mailboxes:", err)
			}
			<-s.saveQueue
		}()
	default:
	}
}

func (s *Store) Append(address string, email *models.Email) {
	s.mu.Lock()
	s.mailboxes[address] = append(s.mailboxes[address], email)
	s.mu.Unlock()
}

func (s *Store) GetMailbox(address string) []*models.Email {
	s.mu.RLock()
	emails, ok := s.mailboxes[address]
	s.mu.RUnlock()
	if !ok {
		return []*models.Email{}
	}
	return emails
}

func (s *Store) GetEmail(address, id string) *models.Email {
	s.mu.RLock()
	emails, ok := s.mailboxes[address]
	s.mu.RUnlock()
	if !ok {
		return nil
	}
	for _, e := range emails {
		if e.ID == id {
			return e
		}
	}
	return nil
}

func (s *Store) CleanExpired(expiryMinutes int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	expiryDuration := time.Duration(expiryMinutes) * time.Minute
	for addr, emails := range s.mailboxes {
		var valid []*models.Email
		for _, e := range emails {
			if now.Sub(e.Date) < expiryDuration {
				valid = append(valid, e)
			}
		}
		if len(valid) == 0 {
			delete(s.mailboxes, addr)
		} else {
			s.mailboxes[addr] = valid
		}
	}
}

func (s *Store) StartCleaner(expiryMinutes int, storageType string) {
	ticker := time.NewTicker(2 * time.Minute)
	go func() {
		for range ticker.C {
			s.CleanExpired(expiryMinutes)
			log.Printf("Cleaned up expired emails, expiry: %d minutes", expiryMinutes)
			if storageType == "file" {
				s.SaveToFile()
			}
		}
	}()
}
