/*
 * TencentBlueKing is pleased to support the open source community by making
 * 蓝鲸智云 - 节点管理 (BlueKing - Node Management) available.
 * Copyright (C) Tencent. All rights reserved.
 * Licensed under the MIT License (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at http://opensource.org/licenses/MIT
 * Unless required by applicable law or agreed to in writing,
 * software distributed under the License is distributed on
 * an "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND,
 * either express or implied. See the License for the
 * specific language governing permissions and limitations under the License.

 * We undertake not to change the open source license (MIT license) applicable

 * to the current version of the project delivered to anyone in the future.
 */

package base

import (
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

const (
	// FieldKeyTestDataID defines the key of data id field.
	FieldKeyTestDataID = "data.id"

	// FieldKeyTestDataName defines the key of data name field.
	FieldKeyTestDataName = "data.name"

	// FieldKeyTestDataEnabled defines the key of data enabled field.
	FieldKeyTestDataEnabled = "data.enabled"

	// FieldKeyTestDataValue defines the key of data value field.
	FieldKeyTestDataValue = "data.value"
)

// TestData represents a test data structure for ORM testing
type TestData struct {
	ID      string `json:"id" bson:"id"`
	Name    string `json:"name" bson:"name"`
	Value   int    `json:"value" bson:"value"`
	Enabled bool   `json:"enabled" bson:"enabled"`
}

// UniqueKey returns the unique key for the test data
func (d *TestData) UniqueKey() string {
	return d.ID
}

// UniqueFields returns the unique fields for the test data
func (d *TestData) UniqueFields() []string {
	return []string{FieldKeyTestDataID}
}

// TestDao implements IDao interface for testing
type TestDao struct {
	client     *mongo.Client
	collection *mongo.Collection
	tableName  string
}

// NewTestDao creates a new test DAO
func NewTestDao(client *mongo.Client, databaseName string) *TestDao {
	tableName := "test_orm_" + uuid.NewString()[:8]
	collection := client.Database(databaseName).Collection(tableName)

	return &TestDao{
		client:     client,
		collection: collection,
		tableName:  tableName,
	}
}

// GetClient returns the MongoDB collection
func (d *TestDao) GetClient() *mongo.Collection {
	return d.collection
}

// GetTableName returns the table name
func (d *TestDao) GetTableName() string {
	return d.tableName
}

// GetIndexes returns the indexes for the collection
func (d *TestDao) GetIndexes() []mongo.IndexModel {
	return []mongo.IndexModel{
		{
			Keys: bson.D{{Key: FieldKeyTestDataName, Value: 1}},
		},
	}
}
