-- +goose Up
ALTER TABLE userData
ADD COLUMN is_chirpy_red BOOLEAN DEFAULT false;

