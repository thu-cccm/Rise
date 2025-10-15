
# Nova

English | [简体中文](README.md)

[![Go](https://img.shields.io/badge/go-1.16.3-green)](https://github.com/golang/go)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](http://nova/blob/main/LICENSE)


## 简介

智算平台，提供容器化计算服务，支持容器实例创建，镜像管理，数据服务，存储等。

## 前序准备

你需要在本地安装 [go](https://github.com/golang/go)，[protoc](https://github.com/protocolbuffers/protobuf)，[kratos](https://github.com/go-kratos/kratos)

## Quick Start

```bash
# Install from source
git clone https://jihulab.com/qsjz/riseunion/nova.git 

# 首次执行
cd nova && make go_get

# 生成proto文件，注入依赖
make generate

# 运行程序
kratos run

# 访问swagger
http://127.0.0.1:8000/q/swagger-ui/

```
---

## Change log
**v1.0 2024-09-14**
1. 【新增】容器实例创建，支持选规格，镜像，存储和数据服务，支持远程连接；
2. 【新增】 基础镜像和自定义镜像管理；
3. 【bug】修复若干显示和交互的 bug；


---

## 目录结构说明
```
├── Dockerfile
├── LICENSE
├── Makefile
├── README.md
├── api        # proto文件 用于http(s)/grpc 交互
├── cmd        # 命令入口
├── config     # 配置文件
├── docs
├── go.mod
├── go.sum
├── internal    # 服务实现
├── third_party # 第三方依赖
└── version.go
```

## License

[MIT](http://nova/blob/main/LICENSE)

Copyright (c) 2024-present riseunion

## Roadmap
[Roadmap](./roadmap.md)

