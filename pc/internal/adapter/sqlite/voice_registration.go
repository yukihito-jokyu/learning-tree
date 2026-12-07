package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voice"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/voiceregistration"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

var _ usecase.VoiceRegistrationRepository = (*VoiceRegistrationRepository)(nil)

// VoiceRegistrationRepository は声の登録の記録の SQLite での実装。
type VoiceRegistrationRepository struct {
	db *sql.DB
}

// NewVoiceRegistrationRepository は VoiceRegistrationRepository を作る。
func NewVoiceRegistrationRepository(db *sql.DB) *VoiceRegistrationRepository {
	return &VoiceRegistrationRepository{db: db}
}

// Create は登録の行を足す。同じ名前の行は、呼び手が同じトランザクションで先に確かめて消す。
func (r *VoiceRegistrationRepository) Create(ctx context.Context, v *voiceregistration.VoiceRegistration) error {
	const q = `
		INSERT INTO voice_registrations (
			id,
			name,
			engine,
			recording_seconds,
			transcript,
			consent_text,
			consented_at,
			state,
			error,
			created_at,
			updated_at
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := conn(ctx, r.db).ExecContext(ctx, q,
		v.ID().String(),
		v.Name(),
		string(v.Engine()),
		v.RecordingSeconds(),
		v.Transcript(),
		v.ConsentText(),
		v.ConsentedAt().UnixMilli(),
		string(v.State()),
		v.Reason(),
		v.CreatedAt().UnixMilli(),
		v.UpdatedAt().UnixMilli(),
	)
	if err != nil {
		return fmt.Errorf("insert voice registration: %w", err)
	}

	return nil
}

// FindByName は名前の行を返す。無ければ voiceregistration.ErrNotFound を返す。
func (r *VoiceRegistrationRepository) FindByName(
	ctx context.Context,
	name string,
) (*voiceregistration.VoiceRegistration, error) {
	const q = `
		SELECT
			id,
			name,
			engine,
			recording_seconds,
			transcript,
			consent_text,
			consented_at,
			state,
			error,
			created_at,
			updated_at
		FROM voice_registrations
		WHERE name = ?
	`

	v, err := scanOne(
		conn(ctx, r.db).QueryRowContext(ctx, q, name),
		scanVoiceRegistration,
		voiceregistration.ErrNotFound,
	)
	if err != nil {
		return nil, fmt.Errorf("select voice registration: %w", err)
	}

	return v, nil
}

// ListRegistering は登録中の行を、作った順に返す。
func (r *VoiceRegistrationRepository) ListRegistering(
	ctx context.Context,
) ([]*voiceregistration.VoiceRegistration, error) {
	const q = `
		SELECT
			id,
			name,
			engine,
			recording_seconds,
			transcript,
			consent_text,
			consented_at,
			state,
			error,
			created_at,
			updated_at
		FROM voice_registrations
		WHERE state = 'registering'
		ORDER BY
			created_at,
			id
	`

	rows, err := conn(ctx, r.db).QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("select registering voices: %w", err)
	}
	defer rows.Close()

	return scanAll(rows, scanVoiceRegistration)
}

// Update は、登録中の行の状態・理由・更新の日時を書き換える（遷移の前の状態が registering であることを条件にする）。
// 登録中の行が無ければ voiceregistration.ErrNotFound を返す。
func (r *VoiceRegistrationRepository) Update(ctx context.Context, v *voiceregistration.VoiceRegistration) error {
	const q = `
		UPDATE voice_registrations
		SET
			state = ?,
			error = ?,
			updated_at = ?
		WHERE id = ?
			AND state = 'registering'
	`

	res, err := conn(ctx, r.db).ExecContext(ctx, q,
		string(v.State()),
		v.Reason(),
		v.UpdatedAt().UnixMilli(),
		v.ID().String(),
	)
	if err != nil {
		return fmt.Errorf("update voice registration: %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("count updated voice registrations: %w", err)
	}

	if n == 0 {
		return voiceregistration.ErrNotFound
	}

	return nil
}

// Delete は行を消す。無ければ voiceregistration.ErrNotFound を返す。
func (r *VoiceRegistrationRepository) Delete(ctx context.Context, id voiceregistration.ID) error {
	const q = `
		DELETE FROM voice_registrations
		WHERE id = ?
	`

	return deleteByID(ctx, r.db, q, id.String(), voiceregistration.ErrNotFound)
}

func scanVoiceRegistration(s scanner) (*voiceregistration.VoiceRegistration, error) {
	var (
		rec                               voiceregistration.Record
		id, engine, state                 string
		consentedAt, createdAt, updatedAt int64
	)

	err := s.Scan(
		&id,
		&rec.Name,
		&engine,
		&rec.RecordingSeconds,
		&rec.Transcript,
		&rec.ConsentText,
		&consentedAt,
		&state,
		&rec.Error,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("scan voice registration: %w", err)
	}

	rec.ID = voiceregistration.ID(id)
	rec.Engine = voice.Engine(engine)
	rec.State = voiceregistration.State(state)
	rec.ConsentedAt = time.UnixMilli(consentedAt).UTC()
	rec.CreatedAt = time.UnixMilli(createdAt).UTC()
	rec.UpdatedAt = time.UnixMilli(updatedAt).UTC()

	return voiceregistration.Reconstruct(rec), nil
}
