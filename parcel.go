package main

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

type ParcelStore struct {
	db *sql.DB
}

func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

func (s ParcelStore) Add(p Parcel) (int, error) {
	res, err := s.db.Exec("INSERT INTO parcel (client, status, address, created_at) VALUES (?, ?, ?, ?)",
		p.Client, p.Status, p.Address, p.CreatedAt,
	)
	if err != nil {
		return 0, fmt.Errorf("error inserting parcel: %w", err)
	}

	// получаем идентификатор последней строки и возвращаем его
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("error getting last insert id: %w", err)
	}

	return int(id), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	p := Parcel{}
	answer := s.db.QueryRow("SELECT number, client, status, address, created_at FROM parcel WHERE number = ?", number)

	err := answer.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
	if err != nil {
		return Parcel{}, fmt.Errorf("error getting parcel: %w", err)
	}
	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	var res []Parcel

	answer, err := s.db.Query("SELECT number, client, status, address, created_at FROM parcel WHERE client = ?", client)
	if err != nil {
		return nil, fmt.Errorf("error getting parcels: %w", err)
	}
	defer answer.Close()

	for answer.Next() {
		p := Parcel{}
		err := answer.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("error scanning row: %w", err)
		}
		res = append(res, p)
	}

	if err := answer.Err(); err != nil {
		return nil, fmt.Errorf("error during iteration: %w", err)
	}

	return res, nil
}

func (s ParcelStore) SetStatus(number int, status string) error {
	_, err := s.db.Exec("UPDATE parcel SET status = ? WHERE number = ?", status, number)
	if err != nil {
		return fmt.Errorf("error updating status: %w", err)
	}
	return nil
}

func (s ParcelStore) SetAddress(number int, address string) error {
	res, err := s.db.Exec("UPDATE parcel SET address = ? WHERE number = ? AND status = 'registered'", address, number)
	if err != nil {
		return fmt.Errorf("error updating address: %w", err)
	}

	count, _ := res.RowsAffected()
	if count == 0 {
		// значит либо номер неверный, либо статус уже не 'registered'
		return fmt.Errorf("could not update address: parcel not found or already sent")
	}
	return nil
}

func (s ParcelStore) Delete(number int) error {
	res, err := s.db.Exec("DELETE FROM parcel WHERE number = ? AND status = 'registered'", number)
	if err != nil {
		return fmt.Errorf("error deleting parcel %d: %w", number, err)
	}

	count, _ := res.RowsAffected()
	if count == 0 {
		// значит, посылка либо уже отправлена, либо её вообще нет
		return fmt.Errorf("parcel %d not found or cannot be deleted (status is not 'registered')", number)
	}
	return nil
}
