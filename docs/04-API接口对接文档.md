# 百炼视频 - API接口对接文档

## 1. 接口概述

本项目对接 New API 兼容接口，用于提交AI视频生成任务并获取结果。

**基础地址**: 用户在设置页面配置的 `api_host`

**认证方式**: 所有请求携带 Header `Authorization: Bearer {api_token}`

## 2. 提交视频生成任务

### 2.1 请求

```
POST {api_host}/v1/video/generations
Content-Type: application/json
Authorization: Bearer {token}
```

### 2.2 请求体结构

```json
{
  "model": "happyhorse-1.0-video-edit",
  "prompt": "让视频中的马头人身角色穿上图片中的条纹毛衣",
  "media": [
    {
      "type": "video",
      "url": "https://minio.example.com/bucket/a1b2c3.mp4"
    },
    {
      "type": "reference_image",
      "url": "https://minio.example.com/bucket/d4e5f6.jpg"
    }
  ],
  "metadata": {
    "resolution": "720P",
    "ratio": "16:9",
    "duration": 10,
    "watermark": false,
    "seed": 12345
  },
  "audio_setting": "auto",
  "prompt_extend": true,
  "audio": false,
  "shot_type": "single"
}
```

### 2.3 请求字段说明

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `model` | string | 是 | 模型标识名 |
| `prompt` | string | 是 | 视频描述文本 |
| `media` | array | 否 | 媒体数据数组 |
| `media[].type` | string | 是 | 媒体类型标识 |
| `media[].url` | string | 是 | 媒体文件公开URL |
| `metadata` | object | 是 | 元数据 |
| `metadata.resolution` | string | 否 | 分辨率档位 |
| `metadata.ratio` | string | 否 | 画面比例 |
| `metadata.duration` | int | 否 | 视频时长(秒) |
| `metadata.watermark` | bool | 否 | 是否添加水印 |
| `metadata.seed` | int | 否 | 随机种子 [0,2147483647] |
| `audio_setting` | string | 否 | 声音控制：auto/origin |
| `prompt_extend` | bool | 否 | Prompt智能改写 |
| `audio` | bool | 否 | 是否生成有声视频 |
| `shot_type` | string | 否 | 镜头类型：single/multi |

### 2.4 响应

```json
{
  "id": "task_0x1pni0guc35ogoASspC60u5GTfibEMl",
  "task_id": "task_0x1pni0guc35ogoASspC60u5GTfibEMl",
  "object": "video",
  "model": "happyhorse-1.0-video-edit",
  "status": "queued",
  "progress": 0,
  "created_at": 1782237705
}
```

| 字段 | 说明 |
|------|------|
| `id` / `task_id` | 任务唯一标识，用于后续轮询 |
| `status` | 初始状态，通常为 "queued" |
| `created_at` | 创建时间戳 |

## 3. 轮询任务状态

### 3.1 请求

```
GET {api_host}/v1/video/generations/{task_id}
Authorization: Bearer {token}
```

### 3.2 响应

```json
{
  "code": "success",
  "message": "",
  "data": {
    "task_id": "task_Cyf8jSZj3Tb4mBQH8r3QHBdXm26dj7aD",
    "status": "SUCCESS",
    "fail_reason": "",
    "result_url": "https://dashscope-result.oss-cn-beijing.aliyuncs.com/output.mp4",
    "progress": "100%",
    "submit_time": 1782110647,
    "start_time": 1782110648,
    "finish_time": 1782110650,
    "quota": 2250000,
    "data": {
      "output": {
        "task_id": "9e47bd43-8561-4dc5-8608-e2e8c417c567",
        "task_status": "SUCCEEDED",
        "video_url": "https://dashscope-result.oss-cn-beijing.aliyuncs.com/output.mp4",
        "orig_prompt": "原始prompt",
        "submit_time": "2026-06-22 14:42:10.189",
        "scheduled_time": "2026-06-22 14:42:11.189",
        "end_time": "2026-06-22 14:43:40.189"
      },
      "request_id": "d24a94dd-59ad-4d1a-acb7-bba2a2ec83a3",
      "usage": {
        "SR": 1080,
        "duration": 13,
        "input_video_duration": 6,
        "output_video_duration": 7,
        "video_count": 1
      }
    }
  }
}
```

### 3.3 状态枚举

| data.status | 本地映射 | 说明 |
|-------------|---------|------|
| PENDING | queued | 排队中 |
| RUNNING | polling | 生成中 |
| PROCESSING | polling | 处理中 |
| SUCCESS | success | 成功 |
| FAILED | failed | 失败 |
| CANCELED | failed | 已取消 |
| UNKNOWN | failed | 未知 |

### 3.4 结果获取

任务成功后，从以下路径提取视频URL：
```
data.data.output.video_url
```

使用统计数据从以下路径提取：
```
data.data.usage
```

## 4. 轮询策略

| 参数 | 值 | 说明 |
|------|-----|------|
| 轮询间隔 | 5秒 | 通过time.Ticker实现 |
| 超时机制 | 无 | 持续轮询直到终态 |
| 并发控制 | 顺序执行 | 逐个轮询活跃任务 |
| 失败处理 | 记录日志继续 | 不中断轮询循环 |

## 5. 错误处理

| HTTP状态码 | 处理方式 |
|-----------|---------|
| 200 | 正常解析 |
| 401 | 认证失败，提示检查Token |
| 404 | 任务不存在 |
| 500+ | 服务器错误，记录日志重试 |
| 网络异常 | 记录错误到poll_logs，等待下次轮询 |

## 6. MinIO上传接口

本项目不通过API上传文件，而是直接上传到MinIO后将URL传递给API。

### 6.1 上传流程

```
本地文件 → MinIO FPutObject → 返回公开URL → 填入API请求media[].url
```

### 6.2 URL格式

```
http(s)://{minio_endpoint}/{bucket}/{sha256_hash}.{ext}
```

示例：
```
https://minio.example.com:9000/video-media/a1b2c3d4e5f6...x8y9z0.mp4
```
