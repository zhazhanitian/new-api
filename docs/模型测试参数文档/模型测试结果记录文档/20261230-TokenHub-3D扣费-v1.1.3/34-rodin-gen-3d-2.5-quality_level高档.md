# 34. rodin-gen-3d-2.5 quality_level高档

> 本文件由 `tokenhub_3d_billing_batch_20261230.js` 生成。价格见 [3D模型价格配置说明.md](../../../渠道模型价格配置说明/3D模型价格配置说明.md)。

> 执行时间：2026/12/30 12:49:20  |  模型：`rodin-gen-3d-2.5`  |  档位：不传 tier，quality_level=high，5.44 元/次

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
    "file_format": "glb",
    "quality_level": "high"
  }
}
```

### 价格变量核对
| 变量 | 请求值 | 说明 |
|---|---|---|
| prompt | 未传 | 本用例计价相关参数 |
| images | 1 张 | 本用例计价相关参数 |
| tier | 未传 | 本用例计价相关参数 |
| quality_level | high | 本用例计价相关参数 |
| texture_mode | 未传 | 本用例计价相关参数 |

### 预期扣费
| 项目 | 值 |
|---|---|
| 预期 HTTP 状态 | 200 |
| 预期预扣 Quota | **372,603** |
| 预期预扣 USD | $0.7452 |
| 预期预扣 RMB | ¥5.440004 |
| 结算方式 | 按档位表达式预扣，成功后不按积分重算 |

### 提交结果
| 项目 | 值 |
|---|---|
| HTTP 状态 | 200（预期 200）✅ |
| 耗时 | 0.72s |
| task_id | `task_YqpKHNmXa1BjiLp6QtDTZ7JAOEkJq7pu` |
| request_id | 20261230044920224300008268d9d66CAa70VO |

```json
{
  "model": "rodin-gen-3d-2.5",
  "object": "3d.generation",
  "status": "QUEUED",
  "task_id": "task_YqpKHNmXa1BjiLp6QtDTZ7JAOEkJq7pu"
}
```

### 扣费分析（提交时）
| 项目 | Quota | RMB |
|---|---|---|
| 任务首次查询 amount | 372,603 | 5.440004 |
| 消费日志 Quota | 372,603 | 5.440004 |
| **预扣金额** | **372,603** | **¥5.440004** |
| 预期扣减 | 372,603 | ¥5.440004 |
| 预扣是否符合 | ✅ 符合 | — |
| 分组倍率 | 1 | — |

### 任务轮询
| 项目 | 值 |
|---|---|
| 最终状态 | **SUCCESS** |
| 轮询次数 | 21 |
| 完成耗时 | 160.2s |
| progress | 100% |
| 输出文件数 | 2 |
| 查询 credits | 5.44 |
| 上游实际积分 | - |

**模型文件**: glb: https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/1403774628/767904d3-7028-41bb-8979-ede30c70d317/base_basic_pbr.glb  
webp: https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/1403774628/767904d3-7028-41bb-8979-ede30c70d317/preview.webp

#### 最终结算（多退少补）
| 项目 | Quota | RMB |
|---|---|---|
| 预扣金额 | 372,603 | ¥5.440004 |
| 平台记录最终消费 | 372,603 | **¥5.440004** |
| 按实际用量应付 | 372,603 | ¥5.440004 |
| 差额 | — | ¥0.000000（无差额） |
| 最终扣费是否符合 | ✅ 最终扣费符合预期 | — |

#### 原始上游响应
```json
{
  "created_at": 1798606320,
  "data": [
    {
      "name": "base_basic_pbr.glb",
      "url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/1403774628/767904d3-7028-41bb-8979-ede30c70d317/base_basic_pbr.glb"
    },
    {
      "name": "preview.webp",
      "url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/1403774628/767904d3-7028-41bb-8979-ede30c70d317/preview.webp"
    }
  ],
  "object": "3d_job",
  "request_id": "fc643567-c2c6-40b2-9826-520b9423fe00",
  "status": "completed"
}
```

#### 网关查询响应
```json
{
  "task_id": "task_YqpKHNmXa1BjiLp6QtDTZ7JAOEkJq7pu",
  "object": "3d.generation",
  "model": "rodin-gen-3d-2.5",
  "status": "SUCCESS",
  "progress": "100%",
  "files": [
    {
      "url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/1403774628/767904d3-7028-41bb-8979-ede30c70d317/base_basic_pbr.glb",
      "format": "glb"
    },
    {
      "url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/1403774628/767904d3-7028-41bb-8979-ede30c70d317/preview.webp",
      "format": "webp"
    }
  ],
  "usage": {
    "input_tokens": 0,
    "output_tokens": 0,
    "total_tokens": 0,
    "credits": 5.44
  },
  "amount": "5.440004",
  "created_at": 1798606320,
  "submit_time": 1798606160,
  "finish_time": 1798606320
}
```

### 消费日志
```json
[
  {
    "id": 4318,
    "user_id": 1,
    "created_at": 1798606160,
    "type": 2,
    "content": "操作 3dGenerate",
    "username": "admin",
    "token_name": "开发部署模型测试",
    "model_name": "rodin-gen-3d-2.5",
    "quota": 372603,
    "prompt_tokens": 0,
    "completion_tokens": 0,
    "use_time": 0,
    "is_stream": false,
    "channel_id": 25,
    "channel_name": null,
    "token_id": 1,
    "group": "default",
    "ip": "",
    "request_id": "20261230044920224300008268d9d66CAa70VO",
    "other": "{\"group_ratio\":1,\"is_task\":true,\"model_price\":0,\"request_path\":\"/v1/3d/generations\"}"
  }
]
```
