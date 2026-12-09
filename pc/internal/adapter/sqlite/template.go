package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/yukihito-jokyu/learning-tree/pc/internal/domain/template"
	"github.com/yukihito-jokyu/learning-tree/pc/internal/usecase"
)

var _ usecase.TemplateRepository = (*TemplateRepository)(nil)

// TemplateRepository はテンプレートの記録の SQLite での実装。
type TemplateRepository struct {
	db *sql.DB
}

// NewTemplateRepository は TemplateRepository を作る。
func NewTemplateRepository(db *sql.DB) *TemplateRepository {
	return &TemplateRepository{db: db}
}

// Create はテンプレートの行を1つ足す。
func (r *TemplateRepository) Create(ctx context.Context, t *template.Template) error {
	const q = `
		INSERT INTO templates (
			id,
			kind,
			name,
			description,
			length_label,
			body,
			state,
			revision,
			created_at,
			updated_at
		)
		VALUES (
			?,
			?,
			?,
			?,
			?,
			?,
			?,
			?,
			?,
			?
		)
	`

	_, err := conn(ctx, r.db).ExecContext(ctx, q,
		t.ID().String(),
		string(t.Kind()),
		t.Name(),
		t.Description(),
		t.LengthLabel(),
		t.Body(),
		string(t.State()),
		t.Revision(),
		t.CreatedAt().UnixMilli(),
		t.UpdatedAt().UnixMilli(),
	)
	if err != nil {
		return fmt.Errorf("insert template: %w", err)
	}

	return nil
}

// FindByID は ID でテンプレートを取る。なければ template.ErrNotFound を返す。
func (r *TemplateRepository) FindByID(ctx context.Context, id template.ID) (*template.Template, error) {
	const q = `
		SELECT
			id,
			kind,
			name,
			description,
			length_label,
			body,
			state,
			revision,
			created_at,
			updated_at
		FROM templates
		WHERE id = ?
	`

	return scanOne(conn(ctx, r.db).QueryRowContext(ctx, q, id.String()), scanTemplate, template.ErrNotFound)
}

// Update は、保存した版が t.Revision() - 1 のときだけ、中身・状態・版・最後に保存した時刻を書き換える。
// 書き換えた行が無ければ usecase.ErrRevisionConflict を返す（同じトランザクションの中で取ってから直すので、行が無いことはない）。
func (r *TemplateRepository) Update(ctx context.Context, t *template.Template) error {
	const q = `
		UPDATE templates
		SET
			name = ?,
			description = ?,
			length_label = ?,
			body = ?,
			state = ?,
			revision = ?,
			updated_at = ?
		WHERE id = ?
			AND revision = ?
	`

	res, err := conn(ctx, r.db).ExecContext(ctx, q,
		t.Name(),
		t.Description(),
		t.LengthLabel(),
		t.Body(),
		string(t.State()),
		t.Revision(),
		t.UpdatedAt().UnixMilli(),
		t.ID().String(),
		t.Revision()-1,
	)
	if err != nil {
		return fmt.Errorf("update template: %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("count updated templates: %w", err)
	}

	if n == 0 {
		return usecase.ErrRevisionConflict
	}

	return nil
}

// List はすべてのテンプレートを、最後に保存した順（新しいものから。同じ時刻なら id の順）に返す。
func (r *TemplateRepository) List(ctx context.Context) ([]*template.Template, error) {
	const q = `
		SELECT
			id,
			kind,
			name,
			description,
			length_label,
			body,
			state,
			revision,
			created_at,
			updated_at
		FROM templates
		ORDER BY
			updated_at DESC,
			id
	`

	rows, err := conn(ctx, r.db).QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("select templates: %w", err)
	}

	templates, err := scanAll(rows, scanTemplate)

	return templates, errors.Join(err, closeRows(rows))
}

// Delete は、ID のテンプレートの行を消す。行が無ければ template.ErrNotFound を返す。
func (r *TemplateRepository) Delete(ctx context.Context, id template.ID) error {
	const q = `
		DELETE FROM templates
		WHERE id = ?
	`

	return deleteByID(ctx, r.db, q, id.String(), template.ErrNotFound)
}

// ListUsages は、すべてのテンプレートの、どれかのプロジェクトの既定か・使った回数を、id の順に返す。既定かは削除中のプロジェクトを数えない。
// 使った回数は、テンプレートを使った作成の依頼のうち、取り消し中（canceling）でも取り消し済み（canceled）でもないものの数。
func (r *TemplateRepository) ListUsages(ctx context.Context) ([]usecase.TemplateUsage, error) {
	const q = `
		SELECT
			t.id,
			EXISTS (
				SELECT 1
				FROM projects AS p
				WHERE (p.default_root_template_id = t.id OR p.default_derive_template_id = t.id)
					AND p.deleting_at IS NULL
			),
			(
				SELECT COUNT(*)
				FROM requests AS r
				WHERE r.template_id = t.id
					AND r.state NOT IN ('canceling', 'canceled')
			)
		FROM templates AS t
		ORDER BY
			t.id
	`

	rows, err := conn(ctx, r.db).QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("select template usages: %w", err)
	}

	usages, err := scanAll(rows, scanTemplateUsage)

	return usages, errors.Join(err, closeRows(rows))
}

// scanTemplateUsage は、ListUsages の1行を読む。
func scanTemplateUsage(row scanner) (usecase.TemplateUsage, error) {
	var (
		id        string
		isDefault bool
		useCount  int64
	)

	if err := row.Scan(&id, &isDefault, &useCount); err != nil {
		return usecase.TemplateUsage{}, fmt.Errorf("scan template usage: %w", err)
	}

	return usecase.TemplateUsage{TemplateID: template.ID(id), IsDefault: isDefault, UseCount: useCount}, nil
}

// scanTemplate は1行を読む。行が無いときの sql.ErrNoRows は包んで返すので、errors.Is で見分ける。
func scanTemplate(row scanner) (*template.Template, error) {
	var (
		id, kind, name, description, lengthLabel, body, state string
		revision, createdAt, updatedAt                        int64
	)

	err := row.Scan(&id, &kind, &name, &description, &lengthLabel, &body, &state, &revision, &createdAt, &updatedAt)
	if err != nil {
		return nil, fmt.Errorf("scan template: %w", err)
	}

	return template.Reconstruct(template.Record{
		ID:          template.ID(id),
		Kind:        template.Kind(kind),
		Name:        name,
		Description: description,
		LengthLabel: lengthLabel,
		Body:        body,
		State:       template.State(state),
		Revision:    revision,
		CreatedAt:   time.UnixMilli(createdAt).UTC(),
		UpdatedAt:   time.UnixMilli(updatedAt).UTC(),
	}), nil
}
