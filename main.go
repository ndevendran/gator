package main

import (
	_ "github.com/lib/pq"
	"database/sql"
	"github.com/ndevendran/gator/internal/config"
	"github.com/ndevendran/gator/internal/rss"
	"fmt"
	"os"
	"github.com/ndevendran/gator/internal/database"
	"github.com/google/uuid"
	"context"
	"time"
	"strconv"
)

type State struct {
	DB *database.Queries
	Config config.Config
}

type Command struct {
	Name string
	Args []string
}

func middlewareLoggedIn(handler func(s *State, cmd Command, user database.User) error) func(*State, Command) error {
	return func (s *State, cmd Command) error {
		currentUser, err := s.DB.GetUser(context.Background(),
			s.Config.CurrentUserName)
		
		if err != nil {
			return err
		}
		
		return handler(s, cmd, currentUser)
	}
}

func scrapeFeeds(s *State) error {
	nextFeed, err := s.DB.GetNextFeedToFetch(context.Background())
	
	if err != nil {
		return err
	}
	
	err = s.DB.MarkFeedFetched(context.Background(), nextFeed.ID)
	
	if err != nil {
		return err
	}
	
	feed, err := rss.FetchFeed(context.Background(), nextFeed.Url)

	if err != nil {
		return err
	}
	
	for _,item := range feed.Channel.Item {
		publishedAt, err := time.Parse(time.RFC1123Z, item.PubDate)
		err = s.DB.CreatePost(context.Background(), 
			database.CreatePostParams{
				ID: uuid.New(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
				Title: sql.NullString{
					String: item.Title,
					Valid: item.Title != "",
				},
				Url: item.Link,
				Description: sql.NullString{
					String: item.Description,
					Valid: item.Description != "",
				},
				PublishedAt: publishedAt,
				FeedID: nextFeed.ID,
		})
		
		if err != nil {
			fmt.Println(err)
			continue
		}
		
		fmt.Printf("Added Post: %v\n", item.Title)
	}

	 
	return nil
}


func handlerLogin(s *State, cmd Command) error {
	if(len(cmd.Args) == 0) {
		return fmt.Errorf("No args found. Requires username")
	}
	
	loginUser, err := s.DB.GetUser(context.Background(), cmd.Args[0]);
	
	if err != nil {
		return err
	}
	
	fmt.Println(loginUser)
	
	s.Config.SetUser(cmd.Args[0])
	fmt.Println("User has been set")
	return nil
}

func handlerRegister(s *State, cmd Command) error {
	if(len(cmd.Args) == 0) {
		return fmt.Errorf("No args found. Requires username")
	}
	
	createdUser, err := s.DB.CreateUser(context.Background(), 	
	database.CreateUserParams{
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name: cmd.Args[0],
	})
	
	if err != nil {
		return err
	}
	
	fmt.Println(createdUser)
	s.Config.SetUser(cmd.Args[0])
	fmt.Println("User has been set")
	
	return nil
}

func handlerReset(s *State, cmd Command) error {
	err := s.DB.DeleteUsers(context.Background())
	
	if err != nil {
		return err
	}
	
	fmt.Println("Deleted all users...")
	return nil
}

func handlerUsers(s *State, cmd Command) error {
	userList, err := s.DB.GetUsers(context.Background())
	
	if err != nil {
		return err
	}
	
	for i := 0; i < len(userList); i++ {
		userDisplay := userList[i].Name;
		if s.Config.CurrentUserName == userList[i].Name {
			userDisplay = userDisplay + " (current)"
		}
		fmt.Println(userDisplay)
	}
	
	return nil
}

func handlerAgg(s *State, cmd Command) error {
	if(len(cmd.Args) == 0) {
		return fmt.Errorf("No args found. Requires Time Between Requests")
	}
	
	timeBetweenRequests, err := time.ParseDuration(cmd.Args[0])
	

	
	if err != nil {
		return err
	}
	
	
	ticker := time.NewTicker(timeBetweenRequests)
	defer ticker.Stop()
	
	lastTick := time.Now()
	for tickTime := range ticker.C {
		fmt.Println("time since last tick:", tickTime.Sub(lastTick))
		lastTick = tickTime
		start := time.Now()
		scrapeFeeds(s)
		fmt.Println("scrape took:", time.Since(start))
	}
	 
	return nil
}

func handlerAddFeed(s *State, cmd Command, user database.User) error {
	if(len(cmd.Args) < 2) {
		return fmt.Errorf("No enough arguments. Requires name and url")
	}
	
	
	createdFeed, err := s.DB.CreateFeed(context.Background(),
	database.CreateFeedParams{
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name: cmd.Args[0],
		Url: cmd.Args[1],
		UserID: user.ID,
	})
	
	if err != nil {
		return err
	}
	
	_, err = s.DB.CreateFeedFollow(context.Background(),
	database.CreateFeedFollowParams{
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID: user.ID,
		FeedID: createdFeed.ID,
	})
	
	if err != nil {
		return err
	}
	
	return nil
}

func handlerFeeds(s *State, cmd Command) error {
	feeds, err := s.DB.GetFeeds(context.Background())
	
	if err != nil {
		return err
	}
	
	for i := 0; i < len(feeds); i++ {
		fmt.Println(feeds[i].Name)
		fmt.Println(feeds[i].Url)
		currentUser, err := s.DB.GetUserById(context.Background(),
			feeds[i].UserID)
			
		if err != nil {
			return err
		}
		
		fmt.Println(currentUser.Name)
	}
	
	return nil
}

func handlerFollow(s *State, cmd Command, user database.User) error {
	if(len(cmd.Args) == 0) {
		return fmt.Errorf("No args found. Requires RSS Feed URL")
	}
	
	currentFeed, err := s.DB.GetFeedByURL(context.Background(), cmd.Args[0])
	
	if err != nil {
		return err
	}
	
	_, err = s.DB.CreateFeedFollow(context.Background(),
	database.CreateFeedFollowParams{
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID: user.ID,
		FeedID: currentFeed.ID,
	})
	
	if err != nil {
		return err
	}
	
	fmt.Printf("Feed Name: %v, User Name: %v\n", currentFeed.Name, user.Name)
	
	return nil
}

func handlerFollowing(s *State, cmd Command, user database.User) error {
	
	feedFollows, err := s.DB.GetFeedFollowsForUser(context.Background(), user.ID)
	
	if err != nil {
		return err
	}
	
	fmt.Println("Feeds You Are Following:")
	for i := 0; i < len(feedFollows); i++ {
		fmt.Println(feedFollows[i].FeedName) 
	}
	
	return nil	
}

func handlerUnfollow(s *State, cmd Command, user database.User) error {
	if(len(cmd.Args) == 0) {
		return fmt.Errorf("No args found. Requires RSS Feed URL")
	}
	
	currentFeed, err := s.DB.GetFeedByURL(context.Background(), 
		cmd.Args[0])
		
	if err != nil {
		return err;
	}
	
	err = s.DB.DeleteFeedFollow(context.Background(), 
	database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: currentFeed.ID,
	})
	
	if err != nil {
		return err
	}
	
	return nil
}

func handlerBrowse(s *State, cmd Command) error {
	var limit int32
	if(len(cmd.Args) == 0) {
		limit = 2
	} else {
		num64, err := strconv.ParseInt(cmd.Args[0], 10, 32)
		if err != nil {
			return err
		}
		
		limit = int32(num64)
	}
	
	posts, err := s.DB.GetPosts(context.Background(), limit)
	
	if err != nil {
		return err
	}
	
	for _,post := range posts {
		fmt.Printf("Title: %v\n Description: %v\nPublish Date: %v\n\n",
			post.Title, post.Description, post.PublishedAt)
	}
	
	return nil
}

type Commands struct {
	Handlers map[string]func(*State,Command) error
}

func (c *Commands) run(s *State, cmd Command) error {
	if fn, ok := c.Handlers[cmd.Name]; ok && fn != nil {
		err := fn(s, cmd)
	
		if err != nil {
			return err
		}
		
		return nil
	} else {
		return fmt.Errorf("Command not found")
	}
}

func (c *Commands) register(name string, f func(*State, Command) error) {
	c.Handlers[name] = f
}


func main() {
	cfg,err := config.Read()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	
	db, err := sql.Open("postgres", cfg.DBUrl)
	
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	
	dbQueries := database.New(db)
	
	state := State{Config: cfg, DB: dbQueries}
	
	handlers := make(map[string]func(*State, Command) error)
	commands := Commands{
		Handlers: handlers,
	}
	
	commands.register("login", handlerLogin)
	commands.register("register", handlerRegister)
	commands.register("reset", handlerReset)
	commands.register("users", handlerUsers)
	commands.register("agg", handlerAgg)
	commands.register("addfeed", 
		middlewareLoggedIn(handlerAddFeed))
	commands.register("feeds", handlerFeeds)
	commands.register("follow", 
		middlewareLoggedIn(handlerFollow))
	commands.register("following", 
		middlewareLoggedIn(handlerFollowing))
	commands.register("unfollow",
		middlewareLoggedIn(handlerUnfollow))
	commands.register("browse", handlerBrowse)
	
	if(len(os.Args) < 2) {
		fmt.Println("Not enough arguments were provided")
		os.Exit(1)
	}
	
	cmd := Command{ Name: os.Args[1], Args: os.Args[2:]}
	runCommand, exists := commands.Handlers[cmd.Name]
	if !exists {
		fmt.Println("Command doesn't exist")
		os.Exit(1)
	}
	
	err = runCommand(&state, cmd)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	
}
