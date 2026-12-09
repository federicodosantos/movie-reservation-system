CREATE TABLE IF NOT EXISTS movies(
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    slug VARCHAR(110) UNIQUE NOT NULL,
    genre_id INT NOT NULL,
    price INT NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT fk_movies_genres
        FOREIGN KEY (genre_id)
        REFERENCES genres(id)
);
