package model

import (
	"context"
	"fmt"
	"strings"

	sqlx "esx/pkg/sqlstore"
)

const postTagTable = "`post_tag`"

type PostTagModel interface {
	FindTagNamesByPostId(ctx context.Context, postId int64) ([]string, error)
	FindTagNamesByPostIds(ctx context.Context, postIds []int64) (map[int64][]string, error)
	FindPostIdsByTagName(ctx context.Context, tagName string, page, pageSize int) ([]int64, int64, error)
}

type postTagModel struct {
	conn sqlx.SqlConn
}

// NewPostTagModel 读取标签，写入由帖子事务统一处理。
func NewPostTagModel(conn sqlx.SqlConn) PostTagModel {
	return &postTagModel{conn: conn}
}

// FindTagNamesByPostId 返回帖子的全部标签名。
func (m *postTagModel) FindTagNamesByPostId(ctx context.Context, postId int64) ([]string, error) {
	var rows []struct {
		TagName string `db:"tag_name"`
	}
	query := fmt.Sprintf("select `tag_name` from %s where `post_id` = ?", postTagTable)
	err := m.conn.QueryRowsCtx(ctx, &rows, query, postId)
	if err != nil {
		return nil, err
	}

	tagNames := make([]string, 0, len(rows))
	for _, r := range rows {
		tagNames = append(tagNames, r.TagName)
	}
	return tagNames, nil
}

// FindTagNamesByPostIds 批量查询多个帖子的标签，返回 map[postId][]tagName，避免 N+1 查询
func (m *postTagModel) FindTagNamesByPostIds(ctx context.Context, postIds []int64) (map[int64][]string, error) {
	if len(postIds) == 0 {
		return map[int64][]string{}, nil
	}
	placeholders := make([]string, len(postIds))
	args := make([]any, len(postIds))
	for i, id := range postIds {
		placeholders[i] = "?"
		args[i] = id
	}
	var rows []struct {
		PostId  int64  `db:"post_id"`
		TagName string `db:"tag_name"`
	}
	query := fmt.Sprintf("select `post_id`, `tag_name` from %s where `post_id` in (%s)",
		postTagTable, strings.Join(placeholders, ","))
	if err := m.conn.QueryRowsCtx(ctx, &rows, query, args...); err != nil {
		return nil, err
	}
	result := make(map[int64][]string, len(postIds))
	for _, r := range rows {
		result[r.PostId] = append(result[r.PostId], r.TagName)
	}
	return result, nil
}

// FindPostIdsByTagName 查询标签下已发布帖子（JOIN post 过滤 status=1），total 与返回数据一致
func (m *postTagModel) FindPostIdsByTagName(ctx context.Context, tagName string, page, pageSize int) ([]int64, int64, error) {
	offset := (page - 1) * pageSize

	var rows []struct {
		PostId int64 `db:"post_id"`
	}
	query := fmt.Sprintf("select pt.`post_id` from %s pt join `post` p on pt.`post_id`=p.`id` where pt.`tag_name`=? and p.`status`=1 limit ?,?", postTagTable)
	err := m.conn.QueryRowsCtx(ctx, &rows, query, tagName, offset, pageSize)
	if err != nil {
		return nil, 0, err
	}

	var total int64
	countQuery := fmt.Sprintf("select count(*) from %s pt join `post` p on pt.`post_id`=p.`id` where pt.`tag_name`=? and p.`status`=1", postTagTable)
	err = m.conn.QueryRowCtx(ctx, &total, countQuery, tagName)
	if err != nil {
		return nil, 0, err
	}

	postIds := make([]int64, 0, len(rows))
	for _, r := range rows {
		postIds = append(postIds, r.PostId)
	}
	return postIds, total, nil
}
