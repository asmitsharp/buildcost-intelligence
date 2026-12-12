package memory

import (
	"context"
	"strings"
	"time"

	"github.com/buildcost/api/internal/store"
	"github.com/google/uuid"
)

func (s *Store) UpsertGoogleUser(_ context.Context, googleSub, email, fullName, avatarURL string) (store.UserRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	email = strings.ToLower(strings.TrimSpace(email))
	if uid, ok := s.usersBySub[googleSub]; ok {
		u := s.users[uid]
		u.Email = email
		u.FullName = fullName
		u.AvatarURL = avatarURL
		s.users[uid] = u
		s.usersByEmail[email] = uid
		return u, nil
	}
	if uid, ok := s.usersByEmail[email]; ok {
		u := s.users[uid]
		u.GoogleSub = googleSub
		u.FullName = fullName
		u.AvatarURL = avatarURL
		s.users[uid] = u
		s.usersBySub[googleSub] = uid
		return u, nil
	}
	u := store.UserRecord{
		ID:        uuid.NewString(),
		GoogleSub: googleSub,
		Email:     email,
		FullName:  fullName,
		AvatarURL: avatarURL,
		Role:      "CUSTOMER",
		CreatedAt: time.Now().UTC(),
	}
	s.users[u.ID] = u
	s.usersBySub[googleSub] = u.ID
	s.usersByEmail[email] = u.ID
	return u, nil
}

func (s *Store) GetUserByID(_ context.Context, userID string) (store.UserRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.users[userID]
	if !ok {
		return store.UserRecord{}, store.ErrNotFound
	}
	return u, nil
}

func (s *Store) CreateSession(_ context.Context, _ string, tokenHash string, expiresAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[tokenHash] = expiresAt.UTC()
	return nil
}

func (s *Store) IsSessionActive(_ context.Context, tokenHash string) (bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	exp, ok := s.sessions[tokenHash]
	if !ok {
		return false, nil
	}
	return exp.After(time.Now().UTC()), nil
}

func (s *Store) RevokeSession(_ context.Context, tokenHash string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, tokenHash)
	return nil
}

func (s *Store) ListProjectsByOwner(_ context.Context, ownerUserID string) ([]store.ProjectRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]store.ProjectRecord, 0, len(s.projectOrder))
	for _, id := range s.projectOrder {
		p := s.projects[id]
		if p.OwnerUserID == ownerUserID {
			out = append(out, p)
		}
	}
	return out, nil
}
