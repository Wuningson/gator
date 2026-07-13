package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"time"

	config "github.com/Wuningson/gator/internal"
	"github.com/Wuningson/gator/internal/database"
	"github.com/google/uuid"

	_ "github.com/lib/pq"
)

// this is essential the same as doing type State struct { Config: *Config }
type state struct {
	db  *database.Queries
	cfg *config.Config
}

type command struct {
	name      string
	arguments []string
}

type commands struct {
	handlers map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	handler, ok := c.handlers[cmd.name]
	if !ok {
		return fmt.Errorf("invalid command '%s'", cmd.name)
	}

	if err := handler(s, cmd); err != nil {
		return err
	}

	return nil
}

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, c command) error {
		user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
		if err != nil {
			return err
		}

		return handler(s, c, user)
	}
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.handlers[name] = f
}

func handlerLogin(s *state, cmd command) error {
	if len(cmd.arguments) == 0 {
		return fmt.Errorf("login expects a single argument, the username")
	}

	user, err := s.db.GetUser(context.Background(), cmd.arguments[0])
	if err != nil {
		return err
	}

	if err := s.cfg.SetUser(user.Name); err != nil {
		return err
	}

	fmt.Printf("logged in user has been set to %s\n", cmd.arguments[0])

	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.arguments) == 0 {
		return fmt.Errorf("register expects a single argument, the username")
	}

	user, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.arguments[0],
	})

	if err != nil {
		return err
	}

	s.cfg.SetUser(user.Name)
	fmt.Println("user created successfully")
	fmt.Printf("%v", user)

	return nil
}

func handlerReset(s *state, cmd command) error {
	if err := s.db.DeleteUsers(context.Background()); err != nil {
		return err
	}

	return nil
}

func handlerUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return err
	}

	for _, user := range users {
		if user.Name == s.cfg.CurrentUserName {
			fmt.Printf("* %s (current)\n", user.Name)
		} else {
			fmt.Println("*", user.Name)
		}
	}

	return nil
}

func scrapeFeeds(s *state) error {
	next, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}

	if err := s.db.MarkFeedFetchedById(context.Background(), database.MarkFeedFetchedByIdParams{ID: next.ID}); err != nil {
		return err
	}

	feed, err := fetchFeed(context.Background(), next.Url)
	if err != nil {
		return err
	}

	for _, item := range feed.Channel.Item {
		// publishedAt :=

		payload := database.CreatePostParams{
			ID:          uuid.New(),
			FeedID:      next.ID,
			Url:         item.Link,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Description: sql.NullString{String: item.Description},
			Title:       item.Title,
		}

		publishedAt, err := time.Parse(time.RFC1123, item.PubDate)
		if err == nil {
			payload.PublishedAt = sql.NullTime{Time: publishedAt}
		}

		post, err := s.db.CreatePost(context.Background(), payload)

		if err != nil {
			fmt.Println(err)
		}

		fmt.Println(post)
	}

	return nil
}

func handlerAggregate(s *state, cmd command) error {
	if len(cmd.arguments) == 0 {
		return fmt.Errorf("aggregate expects 1 arguments, the time between requests")
	}

	timeBetweenRequests, err := time.ParseDuration(cmd.arguments[0])
	if err != nil {
		return err
	}

	ticker := time.NewTicker(timeBetweenRequests)
	for ; ; <-ticker.C {
		if err := scrapeFeeds(s); err != nil {
			fmt.Println(err)
		}
	}
}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.arguments) != 2 {
		return fmt.Errorf("add feed expects 2 arguments, the name and the url of the feed")
	}

	feed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.arguments[0],
		Url:       cmd.arguments[1],
		UserID:    user.ID,
	})

	if err != nil {
		return err
	}

	if _, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		FeedID:    feed.ID,
		UserID:    user.ID,
	}); err != nil {
		return err
	}

	fmt.Printf("%v", feed)
	return nil
}

func handlerFeeds(s *state, cmd command) error {
	feeds, err := s.db.FetchFeedsForDisplay(context.Background())

	if err != nil {
		return err
	}

	fmt.Printf("%v", feeds)

	return nil
}

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.arguments) == 0 {
		return fmt.Errorf("add feed expects 1 arguments, the url of the feed")
	}

	feed, err := s.db.FetchFeedsByUrl(context.Background(), cmd.arguments[0])
	if err != nil {
		return err
	}

	feedFollow, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		FeedID:    feed.ID,
		UserID:    user.ID,
	})
	if err != nil {
		return err
	}

	fmt.Println(feedFollow)

	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return err
	}

	following, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}

	fmt.Println(following)

	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.arguments) == 0 {
		return fmt.Errorf("unfollow expoects 1 argument, the url of the feed to unfollow")
	}
	feed, err := s.db.FetchFeedsByUrl(context.Background(), cmd.arguments[0])
	if err != nil {
		return err
	}

	if err := s.db.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{UserID: user.ID, FeedID: feed.ID}); err != nil {
		return err
	}

	return nil
}

func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := int32(2)
	if len(cmd.arguments) > 0 {
		intLimit, err := strconv.ParseInt(cmd.arguments[0], 10, 64)
		if err == nil {
			limit = int32(intLimit)
		}
	}

	posts, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  limit,
	})
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(posts)

	return nil
}

func main() {
	userConfig, err := config.Read()
	if err != nil {
		fmt.Printf("error reading is: %v", err)
		return
	}
	db, err := sql.Open("postgres", userConfig.DbUrl)
	if err != nil {
		fmt.Printf("error connecting to postgres is: %v", err)
		return
	}
	dbQueries := database.New(db)

	cliState := state{cfg: &userConfig, db: dbQueries}

	cliCommands := commands{handlers: make(map[string]func(*state, command) error)}

	cliCommands.register("login", handlerLogin)
	cliCommands.register("register", handlerRegister)
	cliCommands.register("reset", handlerReset)
	cliCommands.register("users", handlerUsers)
	cliCommands.register("agg", handlerAggregate)
	cliCommands.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cliCommands.register("feeds", handlerFeeds)
	cliCommands.register("follow", middlewareLoggedIn(handlerFollow))
	cliCommands.register("following", middlewareLoggedIn(handlerFollowing))
	cliCommands.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cliCommands.register("browse", middlewareLoggedIn(handlerBrowse))

	cliArguments := os.Args

	if len(cliArguments) < 2 {
		fmt.Println("cli arguments must be at least 1")
		os.Exit(1)
	}

	cliCommand := command{name: cliArguments[1], arguments: cliArguments[2:]}

	if err := cliCommands.run(&cliState, cliCommand); err != nil {
		fmt.Printf("%v\n", err)
		os.Exit(1)
	}
}
