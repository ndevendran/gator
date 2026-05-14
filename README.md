Gator is an RSS Aggregator. It requires Postgres and Go installed in order to run. Feeds and posts are stored in a local Postgres db

You will need a .gatorconfig.json config file in your Home directory.

The file has two properties:
{"db_url": "example.com", "current_user_name": "username"}

The db_url is the connection string to your Postgres DB. The current_user_name is the name of the currently "logged" in user. Any Feeds and Posts saved will be saved under that user's ID.

You can change the currently logged in user with the gator login command: login <username>
You must register a user before you can login

You can register a new user with the gator register command: register <username>

You can get a list of users with the users command: users

You can add feeds with the addfeed command: addfeed <name> <url>

You can see all feeds with the feeds command: feed

You can follow RSS feeds added by another user with: follow <url>

You can see which feeds the logged in user is following with: following

You can unfollow feeds: unfollow <url>

You can aggregate posts with the agg command which takes a duration. Gator will iterate over all feeds and aggregate posts to the Posts Table with a delay of duration: agg 1m (gator will iterate through all feeds and aggregate posts every 1 minute. Ctrl+C to end)

You can browse aggregated posts with: browse <limit> (If limit is not provided the default is 2)
