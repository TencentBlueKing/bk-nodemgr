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

// Package plugindeployment this package is used to store the need data for plugin deployment.
package plugindeployment

import (
	"github.com/TencentBlueKing/bk-nodemgr/pkg/dao/mongo/base"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	mongoOptions "go.mongodb.org/mongo-driver/mongo/options"
)

func newDao(client *mongo.Database) *dao {
	d := &dao{client: client.Collection(TableName)}
	d.IOrm = base.NewOrm[*Data, Data](d)

	return d
}

type dao struct {
	client *mongo.Collection

	base.IOrm[*Data, Data]
}

// GetClient get the dao's client.
func (d *dao) GetClient() *mongo.Collection {
	return d.client
}

// GetTableName get the dao's table name.
func (d *dao) GetTableName() string {
	return TableName
}

// ExpireTimeSec is the expire time for the data in the database.
const ExpireTimeSec = 7 * 24 * 60

// GetIndexes get the dao's indexes.
func (d *dao) GetIndexes() []mongo.IndexModel {
	indexes := []mongo.IndexModel{
		{
			Keys: bson.D{{Key: FieldKeyExpireAt, Value: 1}},
			Options: mongoOptions.Index().
				SetExpireAfterSeconds(ExpireTimeSec),
		},
		{
			Keys: bson.D{{Key: FieldKeySnapshotInnerIPList, Value: 1}},
		},
		{
			Keys: bson.D{{Key: FieldKeySnapshotInnerIPV6List, Value: 1}},
		},
	}

	return indexes
}
