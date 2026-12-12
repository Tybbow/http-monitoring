package db

import (
	"context"
	"database/sql"
	"errors"

	"monitoring/internal/channel"
	"monitoring/internal/model"
)

// Tickets des connecteurs Jira et ServiceNow (voir channel_tickets dans schema.sql).

const (
	TicketURL   = "url"   // l'incident d'une URL
	TicketGroup = "group" // l'incident d'un groupe
)

// GetTicket : le ticket ouvert par ce connecteur pour cet incident ; found est faux s'il n'en a pas ouvert.
func (s *Store) GetTicket(ctx context.Context, channelID model.ID, scope string, incidentID model.ID) (t channel.Ticket, found bool, err error) {
	err = s.DB.QueryRowContext(ctx, `SELECT ref, url FROM channel_tickets WHERE channel_id = $1 AND scope = $2 AND incident_id = $3`,
		channelID, scope, incidentID).Scan(&t.Ref, &t.URL)
	if errors.Is(err, sql.ErrNoRows) {
		return t, false, nil
	}
	return t, err == nil, err
}

// SaveTicket note le ticket ouvert pour un incident.
func (s *Store) SaveTicket(ctx context.Context, channelID model.ID, scope string, incidentID model.ID, t channel.Ticket) error {
	_, err := s.DB.ExecContext(ctx, `INSERT INTO channel_tickets (channel_id, scope, incident_id, ref, url) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (channel_id, scope, incident_id) DO NOTHING`, channelID, scope, incidentID, t.Ref, t.URL)
	return err
}

// PurgeTickets oublie les tickets de plus de six mois : leur incident est depuis longtemps résolu.
func (s *Store) PurgeTickets(ctx context.Context) error {
	_, err := s.DB.ExecContext(ctx, `DELETE FROM channel_tickets WHERE created_at < now() - interval '180 days'`)
	return err
}
