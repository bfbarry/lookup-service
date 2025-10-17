package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"syscall"
)

type KVStore struct {
	file *os.File
	data []byte
	index map[string]int64
	offset int64 //current write pos
}

//record format: [key_len][val_len][k][v]
const (
	headerSize = 8 //sizeof  key_len+val_len
	initialSize = 1024 * 1024 * 10 
)

func NewKVStore(path string) (*KVStore, error) {
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0644) // code means owner group others: rw, r, r
	if err != nil {
		return nil, err
	}

	stat, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, err
	}

	size := stat.Size()
	if size == 0 {
		if err := file.Truncate(initialSize); err != nil {
			file.Close()
			return nil, err
		}
	}
	size = initialSize

	//mmap
	data, err := syscall.Mmap(int(file.Fd()), 0, int(size), syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)

	if err != nil {
		file.Close()
		return nil, err
	}

	kv := &KVStore{
		file: file,
		data: data,
		index: make(map[string]int64),
		offset: 0,
	}

	if err := kv.rebuildIndex(); err != nil {
		kv.Close()
		return nil, err
	}

	return kv, nil
}

func (kv *KVStore) rebuildIndex() error {
	offset := int64(0)

	for offset < int64(len(kv.data)) {
		if offset+headerSize > int64(len(kv.data)) {
			break
		}

		keyLen := binary.LittleEndian.Uint32(kv.data[offset : offset+4])
		if keyLen == 0 {
			break // no more records
		}

		valueLen := binary.LittleEndian.Uint32(kv.data[offset+4 : offset+8])

		recordSize := headerSize + int64(keyLen) + int64(valueLen)
		if offset+recordSize > int64(len(kv.data)) {
			break
		}

		key := string(kv.data[offset+8 : offset+8+int64(keyLen)])
		kv.index[key] = offset
		offset += recordSize
	}
	kv.offset = offset
	return nil
}

func (kv *KVStore) Put(key, value string) error {
	keyBytes := []byte(key)
	valueBytes := []byte(value)

	recordSize := int64(headerSize + len(keyBytes) + len(valueBytes))

	// regrow check
	if kv.offset+recordSize > int64(len(kv.data)) {
		if err := kv.grow(); err != nil {
			return err
		}
	}

	//header
	binary.LittleEndian.PutUint32(kv.data[kv.offset:kv.offset+4], uint32(len(keyBytes)))
	binary.LittleEndian.PutUint32(kv.data[kv.offset+4:kv.offset+8], uint32(len(valueBytes)))

	//k+v
	copy(kv.data[kv.offset+8:], keyBytes)
	copy(kv.data[kv.offset+8+int64(len(keyBytes)):], valueBytes)

	kv.index[key] = kv.offset
	kv.offset += recordSize

	//TODO: sync to disk
	return nil
}

func (kv *KVStore) Get(key string) (string, bool) {
	offset, exists := kv.index[key]
	if !exists {
		return "", false
	}

	keyLen := binary.LittleEndian.Uint32(kv.data[offset : offset+4])
	valueLen := binary.LittleEndian.Uint32(kv.data[offset+4 : offset+8])

	valueStart := offset + 8 + int64(keyLen)
	valueEnd := valueStart + int64(valueLen)
	value := string(kv.data[valueStart:valueEnd])

	return value, true
}

func (kv *KVStore) grow() error {
	if err := syscall.Munmap(kv.data); err != nil {
		return err
	}

	newSize := int64(len(kv.data)) * 2
	if err := kv.file.Truncate(newSize); err != nil {
		return err
	}

	data, err := syscall.Mmap(int(kv.file.Fd()), 0, int(newSize), syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)

	if err != nil {
		return err
	}

	kv.data = data
	return nil
}

func (kv *KVStore) Close() error {
	if err := syscall.Munmap(kv.data); err != nil {
		return err
	}
	return kv.file.Close()
}

func TestsDb() {
	kv, err := NewKVStore("kvstoretest.db")
	if err != nil {
		panic(err)
	}
	defer kv.Close()

	if err := kv.Put("goog", "google.com"); err != nil {
		panic(err)
	}
	if err := kv.Put("brian", "bfbarry.com"); err != nil {
		panic(err)
	}

	if value, ok := kv.Get("goog"); ok {
		fmt.Printf("Found: %s\n", value)
	}
	if value, ok := kv.Get("brian"); ok {
		fmt.Printf("Found: %s\n", value)
	}
	if value, ok := kv.Get("dude"); !ok {
		fmt.Printf("Key not found: %s\n", value)
	}
}