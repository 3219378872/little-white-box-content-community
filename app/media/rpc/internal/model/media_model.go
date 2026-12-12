package model

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	sqlc "esx/pkg/cachedstore"
	cache "esx/pkg/modelcache"
	sqlx "esx/pkg/sqlstore"
)

const (
	mediaRows          = "`id`,`user_id`,`file_name`,`original_name`,`file_type`,`mime_type`,`url`,`thumbnail_url`,`storage_type`,`bucket`,`object_key`,`thumbnail_object_key`,`file_size`,`width`,`height`,`duration`,`format`,`bit_rate`,`status`,`created_at`,`updated_at`"
	cacheMediaIdPrefix = "cache:media:id:"
	mediaTable         = "`media`"
)

type Media struct {
	Id                 int64          `db:"id"`
	UserId             int64          `db:"user_id"`              // 上传用户ID
	FileName           string         `db:"file_name"`            // 文件名
	OriginalName       sql.NullString `db:"original_name"`        // 原始文件名
	FileType           string         `db:"file_type"`            // 文件类型 image/video/audio
	MimeType           sql.NullString `db:"mime_type"`            // MIME类型
	Url                string         `db:"url"`                  // 访问URL
	ThumbnailUrl       sql.NullString `db:"thumbnail_url"`        // 缩略图URL
	StorageType        int64          `db:"storage_type"`         // 存储类型 1:MinIO 2:OSS
	Bucket             sql.NullString `db:"bucket"`               // 存储桶
	ObjectKey          sql.NullString `db:"object_key"`           // 对象键
	ThumbnailObjectKey sql.NullString `db:"thumbnail_object_key"` // 缩略图对象键
	FileSize           int64          `db:"file_size"`            // 文件大小(字节)
	Width              sql.NullInt64  `db:"width"`                // 宽度
	Height             sql.NullInt64  `db:"height"`               // 高度
	Duration           sql.NullInt64  `db:"duration"`             // 时长(秒)
	Format             sql.NullString `db:"format"`               // 格式
	BitRate            sql.NullInt64  `db:"bit_rate"`             // 比特率
	Status             int64          `db:"status"`               // 状态 0:删除 1:正常 2:处理中
	CreatedAt          time.Time      `db:"created_at"`           // 创建时间
	UpdatedAt          time.Time      `db:"updated_at"`           // 更新时间
}

type MediaModel interface {
	Insert(ctx context.Context, data *Media) (sql.Result, error)
	FindOne(ctx context.Context, id int64) (*Media, error)
	Update(ctx context.Context, data *Media) error
	FindByIds(ctx context.Context, ids []int64) ([]*Media, error)
	DelCache(ctx context.Context, id int64) error
}

type mediaModel struct {
	sqlc.CachedConn
}

// NewMediaModel returns a model for the database table.
func NewMediaModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) MediaModel {
	return &mediaModel{CachedConn: sqlc.NewConn(conn, c, opts...)}
}

// FindByIds 批量按主键查询，一次 WHERE IN 查询，不走缓存。
// 返回切片顺序不保证与入参 ids 一致；软删记录（status=0）由调用方过滤。
func (m *mediaModel) FindByIds(ctx context.Context, ids []int64) ([]*Media, error) {
	if len(ids) == 0 {
		return []*Media{}, nil
	}
	args := make([]any, 0, len(ids))
	for _, id := range ids {
		args = append(args, id)
	}
	placeholders := strings.Repeat("?,", len(ids))
	placeholders = placeholders[:len(placeholders)-1]
	query := fmt.Sprintf("select %s from %s where `id` IN (%s)", mediaRows, mediaTable, placeholders)
	var result []*Media
	if err := m.QueryRowsNoCacheCtx(ctx, &result, query, args...); err != nil {
		return nil, err
	}
	return result, nil
}

// DelCache 删除事务写入后的派生缓存。媒体状态与所有权读取始终直查数据库，
// 不依赖失效成功来保证权限判断。
func (m *mediaModel) DelCache(ctx context.Context, id int64) error {
	mediaIDKey := fmt.Sprintf("%s%v", cacheMediaIdPrefix, id)
	return m.DelCacheCtx(ctx, mediaIDKey)
}

// Keep thumbnail_object_key alongside object_key on both insert and update.
const mediaWriteColumns = "`user_id`,`file_name`,`original_name`,`file_type`,`mime_type`,`url`,`thumbnail_url`,`storage_type`,`bucket`,`object_key`,`thumbnail_object_key`,`file_size`,`width`,`height`,`duration`,`format`,`bit_rate`,`status`"

// mediaWriteValues 按 mediaWriteColumns 的列顺序返回写入参数。
func mediaWriteValues(data *Media) []any {
	return []any{data.UserId, data.FileName, data.OriginalName, data.FileType, data.MimeType,
		data.Url, data.ThumbnailUrl, data.StorageType, data.Bucket, data.ObjectKey,
		data.ThumbnailObjectKey, data.FileSize, data.Width, data.Height, data.Duration,
		data.Format, data.BitRate, data.Status}
}

// Insert 写入完整列（含 thumbnail_object_key），并清理该 ID 的缓存。
func (m *mediaModel) Insert(ctx context.Context, data *Media) (sql.Result, error) {
	values := mediaWriteValues(data)
	return m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		query := fmt.Sprintf("insert into %s (%s) values (%s)", mediaTable, mediaWriteColumns, strings.TrimSuffix(strings.Repeat("?,", len(values)), ","))
		return conn.ExecCtx(ctx, query, values...)
	}, fmt.Sprintf("%s%v", cacheMediaIdPrefix, data.Id))
}

// Update 按主键更新完整列（含 thumbnail_object_key），并清理该 ID 的缓存。
func (m *mediaModel) Update(ctx context.Context, data *Media) error {
	values := append(mediaWriteValues(data), data.Id)
	_, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		query := fmt.Sprintf("update %s set %s=? where `id`=?", mediaTable, strings.ReplaceAll(mediaWriteColumns, ",", "=?,"))
		return conn.ExecCtx(ctx, query, values...)
	}, fmt.Sprintf("%s%v", cacheMediaIdPrefix, data.Id))
	return err
}

// FindOne 按主键直查数据库，未找到返回 ErrNotFound。
func (m *mediaModel) FindOne(ctx context.Context, id int64) (*Media, error) {
	var resp Media
	// Status and ownership authorize media use. Even a fenced cache cannot
	// provide authoritative state when post-commit invalidation fails.
	query := fmt.Sprintf("select %s from %s where `id` = ? limit 1", mediaRows, mediaTable)
	err := m.QueryRowNoCacheCtx(ctx, &resp, query, id)
	switch err {
	case nil:
		return &resp, nil
	case sqlc.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}
