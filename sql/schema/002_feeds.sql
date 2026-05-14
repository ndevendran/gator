-- +goose Up
CREATE TABLE feeds(
	id UUID Primary Key,
	created_at TIMESTAMP NOT NULL,
	updated_at TIMESTAMP NOT NULL,
	name TEXT NOT NULL,
	url TEXT UNIQUE NOT NULL,
	user_id UUID NOT NULL,
	FOREIGN KEY (user_id)
		REFERENCES users(id)
		ON DELETE CASCADE
);

CREATE TABLE feed_follows(
	id UUID Primary Key,
	created_at TIMESTAMP NOT NULL,
	updated_at TIMESTAMP NOT NULL,
	user_id UUID NOT NULL,
	feed_id UUID NOT NULL,
	UNIQUE(user_id, feed_id),
	FOREIGN KEY (user_id)
		REFERENCES users(id)
		ON DELETE CASCADE,
	FOREIGN KEY (feed_id)
		REFERENCES feeds(id)
		ON DELETE CASCADE
);

-- +goose Down
DROP TABLE feeds;

DROP TABLE feed_follows;
