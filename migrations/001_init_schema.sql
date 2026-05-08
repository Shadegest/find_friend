CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    email TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS profiles (
    user_id INT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,

    display_name TEXT NOT NULL,
    about_me TEXT,

    profile_picture TEXT,

    city TEXT NOT NULL,

    latitude DOUBLE PRECISION,
    longitude DOUBLE PRECISION,

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_profiles_city
ON profiles(city);


CREATE TABLE IF NOT EXISTS bios (
    user_id INT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,

    music TEXT NOT NULL,
    food TEXT NOT NULL,
    hobbies TEXT NOT NULL,
    personality TEXT NOT NULL,
    gender TEXT NOT NULL,
    age INT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_bios_music
ON bios(music);

CREATE INDEX IF NOT EXISTS idx_bios_hobbies
ON bios(hobbies);

CREATE INDEX IF NOT EXISTS idx_bios_personality
ON bios(personality);

CREATE INDEX IF NOT EXISTS idx_bios_gender
ON bios(gender);

CREATE INDEX IF NOT EXISTS idx_bios_age
ON bios(age);

CREATE TABLE IF NOT EXISTS preferences (
    user_id INT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,

    preferred_music TEXT,
    preferred_food TEXT,
    preferred_hobbies TEXT,
    preferred_personality TEXT,
    preferred_gender TEXT,
    preferred_age_range TEXT,

    max_distance_km INT DEFAULT 50
);

CREATE TABLE IF NOT EXISTS dismissed_recommendations (
    user_id INT REFERENCES users(id) ON DELETE CASCADE,
    dismissed_user_id INT REFERENCES users(id) ON DELETE CASCADE,

    PRIMARY KEY (user_id, dismissed_user_id)
);

CREATE INDEX IF NOT EXISTS idx_dismissed_user
ON dismissed_recommendations(user_id);

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'connection_status') THEN
        CREATE TYPE connection_status AS ENUM ('PENDING','ACCEPTED','REJECTED');
    END IF;
END$$;

CREATE TABLE IF NOT EXISTS connections (
    id SERIAL PRIMARY KEY,

    requester_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    receiver_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,

    status connection_status NOT NULL DEFAULT 'PENDING',

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),

    CHECK (requester_id <> receiver_id)
);

CREATE INDEX IF NOT EXISTS idx_connections_requester
ON connections(requester_id);

CREATE INDEX IF NOT EXISTS idx_connections_receiver
ON connections(receiver_id);

CREATE UNIQUE INDEX IF NOT EXISTS unique_connection_pair
ON connections (LEAST(requester_id, receiver_id), GREATEST(requester_id, receiver_id));

CREATE TABLE IF NOT EXISTS chats (
    id SERIAL PRIMARY KEY,

    user1_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    user2_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),

    CHECK (user1_id <> user2_id)
);

CREATE UNIQUE INDEX IF NOT EXISTS unique_chat_users
ON chats (LEAST(user1_id, user2_id), GREATEST(user1_id, user2_id));

CREATE TABLE IF NOT EXISTS messages (
    id SERIAL PRIMARY KEY,

    chat_id INT NOT NULL REFERENCES chats(id) ON DELETE CASCADE,
    sender_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,

    content TEXT NOT NULL,

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),

    is_read BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE INDEX IF NOT EXISTS idx_messages_chat
ON messages(chat_id, created_at DESC);
