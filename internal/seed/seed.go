package seed

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var maleNames = []string{
	"Alex", "John", "David", "Daniel", "Lucas",
	"Maksim", "Ivan", "Nikita", "Vladimir", "Sergey",
	"Andrey", "Pavel", "Roman", "Dmitry", "Egor",
}
var femaleNames = []string{
	"Maria", "Emma", "Olivia", "Sophia", "Anna",
	"Elena", "Natalia", "Daria", "Irina", "Ekaterina",
	"Polina", "Alina", "Victoria", "Ksenia", "Yulia",
}

var cities = []struct {
	Name string
	Lat  float64
	Lon  float64
}{
	{"Helsinki", 60.1699, 24.9384},
	{"Espoo", 60.2055, 24.6559},
	{"Tampere", 61.4978, 23.7610},
	{"Turku", 60.4518, 22.2666},
	{"Oulu", 65.0121, 25.4651},
	{"Vantaa", 60.2934, 25.0378},
	{"Jyvaskyla", 62.2426, 25.7473},
	{"Lahti", 60.9827, 25.6615},
	{"Kuopio", 62.8924, 27.6782},
	{"Pori", 61.4851, 21.7974},
	{"Lappeenranta", 61.0587, 28.1887},
	{"Vaasa", 63.0951, 21.6165},
}

var music = []string{"rock", "pop", "jazz", "techno", "hiphop", "kpop", "classic"}
var food = []string{"pizza", "sushi", "pasta", "burger", "salad", "kebab", "meat", "vegetables"}
var hobbies = []string{"gaming", "reading", "sports", "travel", "music", "gym", "running", "anime", "series"}
var personality = []string{"introvert", "extrovert", "ambivert"}
var genders = []string{"male", "female", "prefer_not_to_say"}
var aboutMe = []string{
	"Coffee, long walks, and good playlists.",
	"Always planning the next weekend trip.",
	"Quiet evenings, games, and homemade food.",
	"Looking for someone kind and curious.",
	"Gym after work, movies after gym.",
	"New in town and open to meeting people.",
	"Books, music, and slow Sunday mornings.",
	"I enjoy simple plans and honest conversations.",
}

func Run(db *pgxpool.Pool) error {
	ctx := context.Background()
	rand.Seed(time.Now().UnixNano())

	if _, err := db.Exec(ctx, `TRUNCATE TABLE users RESTART IDENTITY CASCADE`); err != nil {
		return err
	}

	for i := 0; i < 10000; i++ {

		tx, err := db.Begin(ctx)
		if err != nil {
			return err
		}

		// rollback safety, it is used if something goes wrong in one instance of operation we can defer the whole series
		defer tx.Rollback(ctx)

		email := fmt.Sprintf("user_%d_%d@test.com", time.Now().UnixNano(), i) //unique email
		password := "$2a$10$testhash"

		var userID int

		err = tx.QueryRow(ctx,
			`INSERT INTO users (email,password_hash)
			 VALUES ($1,$2)
			 RETURNING id`,
			email,
			password,
		).Scan(&userID)

		if err != nil {
			return err
		}

		gender := genders[rand.Intn(2)] // только male или female для корректного распределения
		var name string
		if gender == "male" {
			name = maleNames[rand.Intn(len(maleNames))]
		} else {
			name = femaleNames[rand.Intn(len(femaleNames))]
		}
		city := cities[rand.Intn(len(cities))]

		lat := city.Lat + (rand.Float64()-0.5)*0.1
		lon := city.Lon + (rand.Float64()-0.5)*0.1

		_, err = tx.Exec(ctx,
			`INSERT INTO profiles (user_id,display_name,about_me,city,latitude,longitude)
				VALUES ($1,$2,$3,$4,$5,$6)`,
			userID,
			name,
			aboutMe[rand.Intn(len(aboutMe))],
			city.Name,
			lat,
			lon,
		)

		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx,
			`INSERT INTO bios (user_id,music,food,hobbies,personality,gender,age)
				VALUES ($1,$2,$3,$4,$5,$6,$7)`,
			userID,
			music[rand.Intn(len(music))],
			food[rand.Intn(len(food))],
			hobbies[rand.Intn(len(hobbies))],
			personality[rand.Intn(len(personality))],
			gender,
			rand.Intn(20)+20,
		)

		if err != nil {
			return err
		}

		if err := tx.Commit(ctx); err != nil { //if the series of transactions is successful  we commit
			return err
		}
	}

	return nil
}
