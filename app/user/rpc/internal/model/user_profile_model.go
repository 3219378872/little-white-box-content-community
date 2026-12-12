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
	userProfileRows              = "`id`,`username`,`password`,`phone`,`email`,`nickname`,`avatar_url`,`bio`,`gender`,`birthday`,`level`,`exp`,`follower_count`,`following_count`,`post_count`,`like_count`,`status`,`favorites_visibility`,`created_at`,`updated_at`"
	userProfileRowsExpectAutoSet = "`id`,`username`,`password`,`phone`,`email`,`nickname`,`avatar_url`,`bio`,`gender`,`birthday`,`level`,`exp`,`follower_count`,`following_count`,`post_count`,`like_count`,`status`,`favorites_visibility`"
	userProfileTable             = "`user_profile`"
)

type UserProfile struct {
	Id                  int64          `db:"id"`                   // 用户ID
	Username            string         `db:"username"`             // 用户名
	Password            string         `db:"password"`             // 密码(加密)
	Phone               sql.NullString `db:"phone"`                // 手机号
	Email               sql.NullString `db:"email"`                // 邮箱
	Nickname            sql.NullString `db:"nickname"`             // 昵称
	AvatarUrl           sql.NullString `db:"avatar_url"`           // 头像URL
	Bio                 sql.NullString `db:"bio"`                  // 个人简介
	Gender              int64          `db:"gender"`               // 性别 0:未知 1:男 2:女
	Birthday            sql.NullTime   `db:"birthday"`             // 生日
	Level               int64          `db:"level"`                // 等级
	Exp                 int64          `db:"exp"`                  // 经验值
	FollowerCount       int64          `db:"follower_count"`       // 粉丝数
	FollowingCount      int64          `db:"following_count"`      // 关注数
	PostCount           int64          `db:"post_count"`           // 帖子数
	LikeCount           int64          `db:"like_count"`           // 获赞数
	Status              int64          `db:"status"`               // 状态 0:禁用 1:正常
	FavoritesVisibility int64          `db:"favorites_visibility"` // 收藏列表可见性 1:公开 2:仅自己
	CreatedAt           time.Time      `db:"created_at"`           // 创建时间
	UpdatedAt           time.Time      `db:"updated_at"`           // 更新时间
}

// Author card cache: display fields only, so follow/post/like counters never
// invalidate it. One hour bounds staleness when a post-commit invalidation
// fails (CORE-053); not-found entries live 60 seconds.
const (
	cacheUserCardPrefix        = "user:card:"
	userCardTTLSeconds         = 3600
	userCardNotFoundTTLSeconds = 60
	userCardRows               = "`id`,`username`,`nickname`,`avatar_url`"
)

// UserCard is the cached author display projection.
type UserCard struct {
	Id        int64  `db:"id"`
	Username  string `db:"username"`
	Nickname  string `db:"nickname"`
	AvatarUrl string `db:"avatar_url"`
}

// userCardKey is the cache key of a user's display card.
func userCardKey(id int64) string { return fmt.Sprintf("%s%d", cacheUserCardPrefix, id) }

type UserProfileModel struct {
	conn  sqlx.SqlConn
	cards sqlc.CachedConn
}

// NewUserProfileModel returns a model whose author cards bypass the cache.
func NewUserProfileModel(conn sqlx.SqlConn) *UserProfileModel {
	return NewCachedUserProfileModel(conn, nil)
}

// NewCachedUserProfileModel caches author cards in c. Every write to card
// fields must go through this model so it can invalidate after commit.
func NewCachedUserProfileModel(conn sqlx.SqlConn, c cache.CacheConf) *UserProfileModel {
	return &UserProfileModel{
		conn: conn,
		cards: sqlc.NewConn(conn, c, func(o *cache.Options) {
			o.TTLSeconds = userCardTTLSeconds
			o.NotFoundTTLSeconds = userCardNotFoundTTLSeconds
		}),
	}
}

// UpdateUserDes 更新用户描述信息
func (m *UserProfileModel) UpdateUserDes(ctx context.Context, userId int64, nickname, avatarUrl, bio string) error {
	query := fmt.Sprintf("update %s set `nickname` = ?, `avatar_url` = ?, `bio` = ? where `id` = ?", userProfileTable)
	_, err := m.cards.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		return conn.ExecCtx(ctx, query, nickname, avatarUrl, bio, userId)
	}, userCardKey(userId))
	return err
}

// FindCardsByIDs returns author cards in request order, omitting unknown IDs.
// Cache misses share one primary-key IN query.
func (m *UserProfileModel) FindCardsByIDs(ctx context.Context, ids []int64) ([]*UserCard, error) {
	cards, err := sqlc.QueryRowsByIDs(ctx, m.cards, ids, userCardKey,
		func(ctx context.Context, conn sqlx.SqlConn, missing []int64) (map[int64]UserCard, error) {
			placeholders := make([]string, len(missing))
			args := make([]any, len(missing))
			for i, id := range missing {
				placeholders[i] = "?"
				args[i] = id
			}
			query := fmt.Sprintf("select %s from %s where `id` in (%s)", userCardRows, userProfileTable, strings.Join(placeholders, ","))
			var rows []struct {
				Id        int64          `db:"id"`
				Username  string         `db:"username"`
				Nickname  sql.NullString `db:"nickname"`
				AvatarUrl sql.NullString `db:"avatar_url"`
			}
			if err := conn.QueryRowsCtx(ctx, &rows, query, args...); err != nil {
				return nil, err
			}
			out := make(map[int64]UserCard, len(rows))
			for _, row := range rows {
				out[row.Id] = UserCard{Id: row.Id, Username: row.Username, Nickname: row.Nickname.String, AvatarUrl: row.AvatarUrl.String}
			}
			return out, nil
		})
	if err != nil {
		return nil, err
	}
	result := make([]*UserCard, 0, len(cards))
	for _, id := range ids {
		if card, ok := cards[id]; ok {
			result = append(result, &card)
		}
	}
	return result, nil
}

// FindByIDs loads profiles for the given ids; missing ids are simply absent.
func (m *UserProfileModel) FindByIDs(ctx context.Context, ids []int64) ([]*UserProfile, error) {
	if len(ids) == 0 {
		return []*UserProfile{}, nil
	}
	placeholders := make([]string, 0, len(ids))
	args := make([]any, 0, len(ids))
	for _, id := range ids {
		placeholders = append(placeholders, "?")
		args = append(args, id)
	}
	query := fmt.Sprintf("select %s from %s where `id` in (%s)", userProfileRows, userProfileTable, strings.Join(placeholders, ","))
	var profiles []*UserProfile
	if err := m.conn.QueryRowsCtx(ctx, &profiles, query, args...); err != nil {
		return nil, err
	}
	return profiles, nil
}

// SearchPublic returns one page of public profiles matching keyword plus the
// total match count.
func (m *UserProfileModel) SearchPublic(
	ctx context.Context,
	keyword string,
	offset, limit int64,
) ([]*UserProfile, int64, error) {
	var total int64
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE %s", userProfileTable, searchPublicPredicate)
	if err := m.conn.QueryRowCtx(ctx, &total, countQuery, keyword, keyword, keyword); err != nil {
		return nil, 0, err
	}
	profiles, err := m.SearchPublicPage(ctx, keyword, offset, limit)
	if err != nil {
		return nil, 0, err
	}
	return profiles, total, nil
}

const searchPublicPredicate = "`status` = 1 AND (LOCATE(?, `username`) > 0 OR LOCATE(?, COALESCE(`nickname`, '')) > 0 OR LOCATE(?, COALESCE(`bio`, '')) > 0)"

// SearchPublicPage returns one page of SearchPublic without counting matches.
func (m *UserProfileModel) SearchPublicPage(
	ctx context.Context,
	keyword string,
	offset, limit int64,
) ([]*UserProfile, error) {
	query := fmt.Sprintf(
		"SELECT %s FROM %s WHERE %s ORDER BY `follower_count` DESC, `id` ASC LIMIT ? OFFSET ?",
		userProfileRows, userProfileTable, searchPublicPredicate,
	)
	profiles := make([]*UserProfile, 0, limit)
	if err := m.conn.QueryRowsCtx(ctx, &profiles, query, keyword, keyword, keyword, limit, offset); err != nil {
		return nil, err
	}
	return profiles, nil
}

// FindOne loads a profile by id; ErrNotFound when missing.
func (m *UserProfileModel) FindOne(ctx context.Context, id int64) (*UserProfile, error) {
	query := fmt.Sprintf("select %s from %s where `id` = ? limit 1", userProfileRows, userProfileTable)
	var resp UserProfile
	err := m.conn.QueryRowCtx(ctx, &resp, query, id)
	switch err {
	case nil:
		return &resp, nil
	case sqlx.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}

// FindOneByPhone loads a profile by phone; ErrNotFound when missing.
func (m *UserProfileModel) FindOneByPhone(ctx context.Context, phone sql.NullString) (*UserProfile, error) {
	var resp UserProfile
	query := fmt.Sprintf("select %s from %s where `phone` = ? limit 1", userProfileRows, userProfileTable)
	err := m.conn.QueryRowCtx(ctx, &resp, query, phone)
	switch err {
	case nil:
		return &resp, nil
	case sqlx.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}

// FindOneByUsername loads a profile by username; ErrNotFound when missing.
func (m *UserProfileModel) FindOneByUsername(ctx context.Context, username string) (*UserProfile, error) {
	var resp UserProfile
	query := fmt.Sprintf("select %s from %s where `username` = ? limit 1", userProfileRows, userProfileTable)
	err := m.conn.QueryRowCtx(ctx, &resp, query, username)
	switch err {
	case nil:
		return &resp, nil
	case sqlx.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}

// Insert creates a profile; unique username/phone conflicts surface as duplicate-key errors.
func (m *UserProfileModel) Insert(ctx context.Context, data *UserProfile) (sql.Result, error) {
	query := fmt.Sprintf("insert into %s (%s) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)", userProfileTable, userProfileRowsExpectAutoSet)
	ret, err := m.conn.ExecCtx(ctx, query, data.Id, data.Username, data.Password, data.Phone, data.Email, data.Nickname, data.AvatarUrl, data.Bio, data.Gender, data.Birthday, data.Level, data.Exp, data.FollowerCount, data.FollowingCount, data.PostCount, data.LikeCount, data.Status, data.FavoritesVisibility)
	return ret, err
}
