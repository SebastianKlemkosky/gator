package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/sebastianklemkosky/gator/internal/database"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := 2
	if len(cmd.args) > 0 {
		n, err := strconv.Atoi(cmd.args[0])
		if err != nil {
			return err
		}
		limit = n
	}

	posts, err := s.db.GetPosts(context.Background(), database.GetPostsParams{
		UserID: user.ID,
		Limit:  int32(limit),
	})

	if err != nil {
		return fmt.Errorf("could not get posts: %w", err)
	}
	for _, post := range posts {
		fmt.Println(post.Title.String) // sql.NullString -> .String
		if post.PublishedAt.Valid {    // sql.NullTime -> check .Valid first
			fmt.Println(post.PublishedAt.Time)
		}
	}
	return nil
}
