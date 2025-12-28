package main

import (
	"database/sql"
	"fmt"
)

type ParcelStore struct {
	db *sql.DB
}

func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

func (s ParcelStore) Add(p Parcel) (int, error) {
	res, err := s.db.Exec("INSERT INTO parcel (client, status, address, created_at) VALUES (:client, :status, :address, :created_at)",
		sql.Named("client", p.Client),
		sql.Named("status", p.Status),
		sql.Named("address", p.Address),
		sql.Named("created_at", p.CreatedAt))
	if err != nil {
		return 0, fmt.Errorf("can't add new parcel: %s", err)
	}

	lastID, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("can't get last ID: %s", err)
	}

	return int(lastID), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	row := s.db.QueryRow("SELECT client, status, address, created_at FROM parcel WHERE number = :number", sql.Named("number", number))
	p := Parcel{}
	if err := row.Scan(&p.Client, &p.Status, &p.Address, &p.CreatedAt); err != nil {
		return Parcel{}, fmt.Errorf("can't read parcel: %s", err)
	}
	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	rows, err := s.db.Query("SELECT number, client, status, address, created_at FROM parcel WHERE client = :client", sql.Named("client", client))
	if err != nil {
		return []Parcel{}, fmt.Errorf("can't get rows for client=%v : %s", client, err)
	}
	defer rows.Close()

	var res []Parcel

	for rows.Next() {
		p := Parcel{}
		if err := rows.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt); err != nil {
			return []Parcel{}, fmt.Errorf("can't read row: %s", err)
		}
		res = append(res, p)
	}

	return res, nil
}

func (s ParcelStore) SetStatus(number int, status string) error {
	_, err := s.db.Exec("UPDATE parcel SET status = :status WHERE number = :number",
		sql.Named("status", status),
		sql.Named("number", number))
	if err != nil {
		return fmt.Errorf("can't set new status: %s", err)
	}

	return nil
}

func (s ParcelStore) SetAddress(number int, address string) error {
	_, err := s.db.Exec("UPDATE parcel SET address = :address WHERE number = :number AND status = 'registered'",
		sql.Named("address", address),
		sql.Named("number", number))
	if err != nil {
		return fmt.Errorf("can't update address: %s", err)
	}

	return nil
}

func (s ParcelStore) Delete(number int) error {
	_, err := s.db.Exec("DELETE FROM parcel WHERE number= :number AND status = 'registered'", sql.Named("number", number))
	if err != nil {
		return fmt.Errorf("can't delete parcel(wrong number or status not registered): %s", err)
	}
	return nil
}

// вспомогательная функция для удаления всех записей, чтобы было удобно тестировать
func (s ParcelStore) ClearTable(number int) error {
	_, err := s.db.Exec("DELETE FROM parcel")
	if err != nil {
		return fmt.Errorf("can't clear table")
	}
	return nil
}
