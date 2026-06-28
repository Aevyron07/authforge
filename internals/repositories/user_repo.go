package repositories

import (
	"authforge/internals/models"
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepo struct {
	DB *pgxpool.Pool
}

func NewUserRepo(db *pgxpool.Pool) *UserRepo {
	return &UserRepo{
		DB: db,
	}
}

func (r *UserRepo) CreateUser(
	ctx context.Context,
	user *models.User,
) (int64,error) {	

	query := `
	INSERT INTO users (
		email,
		password_hash
	)
	VALUES ($1, $2)
	RETURNING id
	`
	var userID int64

	err := r.DB.QueryRow(
			ctx,
			query,
			user.Email,
			user.PasswordHash,
		).Scan(&userID)

	if err != nil {
		return 0, err
	}

	return userID, nil
}

func (r *UserRepo) GetUserByEmail (ctx context.Context, email string) (*models.User,error){
	query := `
	SELECT
		id,
		email,
		password_hash,
		created_at,
		updated_at
	FROM users
	WHERE email = $1
	`
	var user models.User

	err := r.DB.QueryRow(ctx ,query ,email).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return  &user, nil
}


func (u *UserRepo) GetUserById(ctx context.Context, id int64) (*models.User, error){
	query := `
	SELECT
		id,
		email,
		created_at,
		updated_at
	FROM users
	WHERE id = $1
	`
	var user models.User

	err := u.DB.QueryRow(ctx ,query ,id).Scan(
		&user.ID,
		&user.Email,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return  &user, nil
}

func (u *UserRepo) ExistsByEmail (ctx context.Context, email string) (bool ,error){
	query:= `
		SELECT EXISTS(
			SELECT 1
			FROM users
			WHERE email = $1
		)
	`

	var exists bool

	err := u.DB.QueryRow(ctx,query,email,).Scan(&exists)

	if err != nil {
		return false, err
	}

	return exists, nil
}

func (r *UserRepo) UpdateEmailVerified(ctx context.Context,userID int64) error {

	query := `
	UPDATE users
	SET email_verified = true
	WHERE id = $1
	`
	
	_, err := r.DB.Exec(ctx,query,userID)

	return err
}

func (r *UserRepo) UpdatePassword(ctx context.Context,userID int64,	passwordHash string) error  {
	query:= `
	UPDATE users
	SET password_hash = $1
	WHERE id = $2;
	`

	_,err:=r.DB.Exec(ctx,query,passwordHash,userID)

	return err
}