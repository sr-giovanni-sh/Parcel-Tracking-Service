package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"
)

var (
	/* randSource источник псевдо случайных чисел.
	   Для повышения уникальности в качестве seed
	   используется текущее время в unix формате (в виде числа)
	*/
	randSource = rand.NewSource(time.Now().UnixNano())
	//randRange использует randSource для генерации случайных чисел
	randRange = rand.New(randSource)
)

// getTestParcel возвращает тестовую посылку
func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

// TestAddGetDelete проверяет добавление, получение и удаление посылки
func TestAddGetDelete(t *testing.T) {

	db, err := sql.Open("sqlite", "tracker.db")
	if err != nil {
		t.Fatalf("error opening db: %v", err)
	}
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	id, err := store.Add(parcel)
	if id == 0 {
		t.Fatal("expected non-zero id after Add")
	}
	if err != nil {
		t.Fatalf("error adding parcel: %v", err)
	}

	// get
	parcel.Number = id

	p, err := store.Get(id)
	if err != nil {
		t.Fatalf("error getting parcel: %v", err)
	}
	if p != parcel {
		t.Errorf("expected parcel %+v, got %+v", parcel, p)
	}

	// delete
	err = store.Delete(id)
	if err != nil {
		t.Fatalf("error deleting parcel: %v", err)
	}
	p, err = store.Get(id)
	if err == nil {
		t.Errorf("expected error getting parcel after deletion")
	}
}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {

	db, err := sql.Open("sqlite", "tracker.db")
	if err != nil {
		t.Fatalf("error opening db: %v", err)
	}
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	id, err := store.Add(parcel)
	if id == 0 {
		t.Fatal("expected non-zero id after Add")
	}
	if err != nil {
		t.Fatalf("error adding parcel: %v", err)
	}
	parcel.Number = id

	// set address
	newAddress := "new test address"
	err = store.SetAddress(id, newAddress)
	if err != nil {
		t.Fatalf("error setting address: %v", err)
	}

	// check
	res, err := store.Get(id)
	if err != nil {
		t.Fatalf("error getting parcel: %v", err)
	}
	if newAddress != res.Address {
		t.Errorf("expected address %s, got %s", newAddress, res.Address)
	}
}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db")
	if err != nil {
		t.Fatalf("error opening db: %v", err)
	}
	defer db.Close()
	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	id, err := store.Add(parcel)
	if id == 0 {
		t.Fatal("expected non-zero id after Add")
	}
	if err != nil {
		t.Fatalf("error adding parcel: %v", err)
	}
	parcel.Number = id

	// set status
	err = store.SetStatus(parcel.Number, ParcelStatusDelivered)
	if err != nil {
		t.Fatalf("error setting status: %v", err)
	}

	// check
	res, err := store.Get(id)
	if err != nil {
		t.Fatalf("error getting parcel: %v", err)
	}
	if res.Status != ParcelStatusDelivered {
		t.Errorf("expected status %s, got %s", ParcelStatusDelivered, res.Status)
	}
}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {

	db, err := sql.Open("sqlite", "tracker.db")
	if err != nil {
		t.Fatalf("error opening db: %v", err)
	}
	defer db.Close()
	store := NewParcelStore(db)

	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}

	// задаём всем посылкам один и тот же идентификатор клиента
	client := randRange.Intn(10_000_000)
	parcels[0].Client = client
	parcels[1].Client = client
	parcels[2].Client = client

	// add
	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i])
		if err != nil {
			t.Fatalf("error adding parcel: %v", err)
		}
		if id == 0 {
			t.Fatal("expected non-zero id after Add")
		}
		// обновляем идентификатор добавленной у посылки
		parcels[i].Number = id

		/* сохраняем добавленную посылку в структуру map,
		   чтобы её можно было легко достать по идентификатору посылки
		*/
		parcelMap[id] = parcels[i]
	}

	// get by client
	storedParcels, err := store.GetByClient(client)
	if err != nil {
		t.Fatalf("error getting parcels: %v", err)
	}

	if len(parcelMap) != len(storedParcels) {
		t.Errorf("expected %d parcels, got %d", len(parcelMap), len(storedParcels))
	}

	// check
	for _, parcel := range storedParcels {
		original, ok := parcelMap[parcel.Number]
		if !ok {
			t.Errorf("parcel with ID %d was not found in the original set", parcel.Number)
			continue
		}
		if parcel != original {
			t.Errorf("parcel mismatch for ID %d: expected %+v, got %+v", parcel.Number, original, parcel)
		}
	}
}
