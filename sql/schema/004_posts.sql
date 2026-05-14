-- +goose Up
CREATE TABLE posts(
	id UUID Primary Key,
	created_at TIMESTAMP NOT NULL,
	updated_at TIMESTAMP NOT NULL,
	title TEXT,
	url TEXT UNIQUE NOT NULL,
	description TEXT,
	published_at TIMESTAMP NOT NULL,
	feed_id UUID NOT NULL
);
