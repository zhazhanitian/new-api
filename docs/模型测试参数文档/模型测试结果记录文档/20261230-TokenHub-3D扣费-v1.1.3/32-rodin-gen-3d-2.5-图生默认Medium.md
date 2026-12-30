# 32. rodin-gen-3d-2.5 图生默认Medium

> 本文件由 `tokenhub_3d_billing_batch_20261230.js` 生成。价格见 [3D模型价格配置说明.md](../../../渠道模型价格配置说明/3D模型价格配置说明.md)。

> 执行时间：2026/12/30 12:45:30  |  模型：`rodin-gen-3d-2.5`  |  档位：默认 Medium，2.72 元/次

### 调用参数
```json
{
  "model": "rodin-gen-3d-2.5",
  "metadata": {
    "images": [
      {
        "url": "https://seekingliren.oss-cn-hangzhou.aliyuncs.com/admin/uploads/1785809772583-jq2pzivz.jpeg"
      }
    ],
    "file_format": "glb"
  }
}
```

### 价格变量核对
| 变量 | 请求值 | 说明 |
|---|---|---|
| prompt | 未传 | 本用例计价相关参数 |
| images | 1 张 | 本用例计价相关参数 |
| tier | 未传，默认 Medium | 本用例计价相关参数 |
| quality_level | 未传 | 本用例计价相关参数 |
| texture_mode | 未传 | 本用例计价相关参数 |

### 预期扣费
| 项目 | 值 |
|---|---|
| 预期 HTTP 状态 | 200 |
| 预期预扣 Quota | **186,302** |
| 预期预扣 USD | $0.3726 |
| 预期预扣 RMB | ¥2.720009 |
| 结算方式 | 按档位表达式预扣，成功后不按积分重算 |

### 提交结果
| 项目 | 值 |
|---|---|
| HTTP 状态 | 200（预期 200）✅ |
| 耗时 | 0.79s |
| task_id | `task_J3KJNH7u3FoLdYqOC77jePNDKx1p9EvN` |
| request_id | 202612300445304962620008268d9d6AHY0AlqJ |

```json
{
  "model": "rodin-gen-3d-2.5",
  "object": "3d.generation",
  "status": "QUEUED",
  "task_id": "task_J3KJNH7u3FoLdYqOC77jePNDKx1p9EvN"
}
```

### 扣费分析（提交时）
| 项目 | Quota | RMB |
|---|---|---|
| 任务首次查询 amount | 186,302 | 2.720009 |
| 消费日志 Quota | 186,302 | 2.720009 |
| **预扣金额** | **186,302** | **¥2.720009** |
| 预期扣减 | 186,302 | ¥2.720009 |
| 预扣是否符合 | ✅ 符合 | — |
| 分组倍率 | 1 | — |

### 任务轮询
| 项目 | 值 |
|---|---|
| 最终状态 | **SUCCESS** |
| 轮询次数 | 13 |
| 完成耗时 | 96.1s |
| progress | 100% |
| 输出文件数 | 2 |
| 查询 credits | 2.72 |
| 上游实际积分 | - |

**模型文件**: glb: https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/1403774628/3ac61d5d-699f-454c-9892-a96da2eea36a/base_basic_pbr.glb  
webp: https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/1403774628/3ac61d5d-699f-454c-9892-a96da2eea36a/preview.webp

#### 最终结算（多退少补）
| 项目 | Quota | RMB |
|---|---|---|
| 预扣金额 | 186,302 | ¥2.720009 |
| 平台记录最终消费 | 186,302 | **¥2.720009** |
| 按实际用量应付 | 186,302 | ¥2.720009 |
| 差额 | — | ¥0.000000（无差额） |
| 最终扣费是否符合 | ✅ 最终扣费符合预期 | — |

#### 原始上游响应
```json
{
  "created_at": 1798606026,
  "data": [
    {
      "name": "base_basic_pbr.glb",
      "url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/1403774628/3ac61d5d-699f-454c-9892-a96da2eea36a/base_basic_pbr.glb"
    },
    {
      "name": "preview.webp",
      "url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/1403774628/3ac61d5d-699f-454c-9892-a96da2eea36a/preview.webp"
    }
  ],
  "object": "3d_job",
  "request_id": "3c00b03b-ccd9-4fa5-bad6-bd83b318d658",
  "status": "completed"
}
```

#### 网关查询响应
```json
{
  "task_id": "task_J3KJNH7u3FoLdYqOC77jePNDKx1p9EvN",
  "object": "3d.generation",
  "model": "rodin-gen-3d-2.5",
  "status": "SUCCESS",
  "progress": "100%",
  "files": [
    {
      "url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/1403774628/3ac61d5d-699f-454c-9892-a96da2eea36a/base_basic_pbr.glb",
      "format": "glb"
    },
    {
      "url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/1403774628/3ac61d5d-699f-454c-9892-a96da2eea36a/preview.webp",
      "format": "webp"
    }
  ],
  "usage": {
    "input_tokens": 0,
    "output_tokens": 0,
    "total_tokens": 0,
    "credits": 2.72
  },
  "amount": "2.720009",
  "created_at": 1798606026,
  "submit_time": 1798605931,
  "finish_time": 1798606026
}
```

### 消费日志
```json
[
  {
    "id": 4316,
    "user_id": 1,
    "created_at": 1798605931,
    "type": 2,
    "content": "操作 3dGenerate",
    "username": "admin",
    "token_name": "开发部署模型测试",
    "model_name": "rodin-gen-3d-2.5",
    "quota": 186302,
    "prompt_tokens": 0,
    "completion_tokens": 0,
    "use_time": 0,
    "is_stream": false,
    "channel_id": 25,
    "channel_name": null,
    "token_id": 1,
    "group": "default",
    "ip": "",
    "request_id": "202612300445304962620008268d9d6AHY0AlqJ",
    "other": "{\"group_ratio\":1,\"is_task\":true,\"model_price\":0,\"request_path\":\"/v1/3d/generations\"}"
  }
]
```
