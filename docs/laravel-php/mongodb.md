# MongoDB

- [简介](#introduction)
- [安装](#installation)
    - [MongoDB 驱动程序](#mongodb-driver)
    - [启动 MongoDB 服务器](#starting-a-mongodb-server)
    - [安装LaravelMongoDB包](#install-the-laravel-mongodb-package)
- [配置](#configuration)
- [特点](#features)

<a name="introduction"></a>
## 简介

[MongoDB](https://www.mongodb.com/resources/products/fundamentals/why-use-mongodb)是最流行的NoSQL面向文档的数据库之一，用于其高写入负载（对于分析或物联网有用）和高可用性（易于设置具有自动故障转移的副本集）。它还可以轻松地对数据库进行分片以实现水平可扩展性，并具有强大的查询语言来执行聚合、文本搜索或地理空间查询。

MongoDB 数据库中的每条记录都是用 BSON（数据的二进制表示形式）描述的文档，而不是像 SQL 数据库那样将数据存储在行或列的表中。然后，应用程序可以以 JSON 格式检索此信息。它支持多种数据类型，包括文档、数组、嵌入文档和二进制数据。

在通过Laravel使用MongoDB之前，我们建议通过Composer安装并使用`mongodb/laravel-mongodb`包。 `laravel-mongodb`包由 MongoDB 官方维护，虽然PHP通过 MongoDB 驱动程序原生支持 MongoDB，但[Laravel MongoDB](https://www.mongodb.com/docs/drivers/php/laravel-mongodb/)包提供了与Eloquent和其他Laravel功能更丰富的集成：

```shell
composer require mongodb/laravel-mongodb
```

<a name="installation"></a>
## 安装

<a name="mongodb-driver"></a>
### MongoDB 驱动程序

要连接MongoDB数据库，需要`mongodb` PHP扩展名。如果您使用[Laravel 畜群](https://herd.laravel.com)进行本地开发或通过`php.new`安装PHP，则您的系统上已经安装了此扩展。但是，如果您需要手动安装扩展，可以通过 PECL 进行安装：

```shell
pecl install mongodb
```

或者，您可以使用官方PHP扩展安装程序[PIE](https://github.com/php/pie)来安装扩展：

```shell
pie install mongodb/mongodb-extension
```

有关安装 MongoDB PHP扩展的更多信息，请查看[MongoDBPHP扩展安装说明](https://www.php.net/manual/en/mongodb.installation.php)。

<a name="starting-a-mongodb-server"></a>
### 启动 MongoDB 服务器

MongoDB 社区服务器可用于在本地运行 MongoDB，并且可安装在 Windows、macOS、Linux 上或作为 Docker 容器安装。了解如何安装MongoDB，请参考[官方 MongoDB 社区安装指南](https://docs.mongodb.com/manual/administration/install-community/)。

MongoDB服务器的连接字符串可以在你的`.env`文件中设置：

```ini
MONGODB_URI="mongodb://localhost:27017"
MONGODB_DATABASE="laravel_app"
```

如果要将 MongoDB 托管在云中，请考虑使用[MongoDB 阿特拉斯](https://www.mongodb.com/cloud/atlas)。
要从应用程序本地访问 MongoDB Atlas 集群，您需要[在集群的网络设置中添加您自己的IP地址](https://www.mongodb.com/docs/atlas/security/add-ip-address-to-list/)到项目的 IP 访问列表。

MongoDB Atlas的连接字符串也可以在你的`.env`文件中设置：

```ini
MONGODB_URI="mongodb+srv://<username>:<password>@<cluster>.mongodb.net/<dbname>?retryWrites=true&w=majority"
MONGODB_DATABASE="laravel_app"
```

<a name="install-the-laravel-mongodb-package"></a>
### 安装LaravelMongoDB包

最后使用Composer安装LaravelMongoDB包：

```shell
composer require mongodb/laravel-mongodb
```

> [!NOTE]
> 如果未安装`mongodb` PHP扩展，则此软件包安装将失败。 CLI 和 Web 服务器之间的PHP配置可能有所不同，因此请确保在两种配置中都启用了扩展。

<a name="configuration"></a>
## 配置

您可以通过应用程序的`config/database.php`配置文件配置 MongoDB 连接。在此文件中，添加使用`mongodb`驱动程序的`mongodb`连接：

```php
'connections' => [
    'mongodb' => [
        'driver' => 'mongodb',
        'dsn' => env('MONGODB_URI', 'mongodb://localhost:27017'),
        'database' => env('MONGODB_DATABASE', 'laravel_app'),
    ],
],
```

<a name="features"></a>
## 特点

配置完成后，您可以在应用程序中使用`mongodb`包和数据库连接来利用各种强大的功能：

- [使用Eloquent](https://www.mongodb.com/docs/drivers/php/laravel-mongodb/current/eloquent-models/)，模型可以存储在MongoDB集合中。除了标准的Eloquent功能之外，LaravelMongoDB 包还提供了附加功能，例如嵌入关系。该包还提供对 MongoDB 驱动程序的直接访问，可用于执行原始查询和聚合管道等操作。
- [编写复杂的查询](https://www.mongodb.com/docs/drivers/php/laravel-mongodb/current/query-builder/)使用查询生成器。
- [相似度/矢量搜索](https://www.mongodb.com/docs/drivers/php/laravel-mongodb/current/fundamentals/vector-search/)使用向量嵌入和`vectorSearch` Eloquent方法。
- `mongodb` [缓存驱动程序](https://www.mongodb.com/docs/drivers/php/laravel-mongodb/current/cache/)优化为利用TTL索引等MongoDB特性，自动清除过期的缓存条目。
- [调度和处理队列任务](https://www.mongodb.com/docs/drivers/php/laravel-mongodb/current/queues/)与`mongodb`排队驱动。
- [在 GridFS 中存储文件](https://www.mongodb.com/docs/drivers/php/laravel-mongodb/current/filesystems/)，经[Flysystem的 GridFS 适配器](https://flysystem.thephpleague.com/docs/adapter/gridfs/)。
- [全文检索](https://www.mongodb.com/docs/drivers/php/laravel-mongodb/current/scout/)使用`mongodb` Scout引擎。
- 大多数使用数据库连接或Eloquent的第三方包都可以与 MongoDB 一起使用。

要继续学习如何使用MongoDB和Laravel，请参考MongoDB的[快速入门指南](https://www.mongodb.com/docs/drivers/php/laravel-mongodb/current/quick-start/)。
