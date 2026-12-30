# 12. hy-3d-polygen-flash-image-3.0 图生低模

> 本文件由 `tokenhub_3d_billing_batch_20261230.js` 生成。价格见 [3D模型价格配置说明.md](../../../渠道模型价格配置说明/3D模型价格配置说明.md)。

> 执行时间：2026/12/30 10:34:58  |  模型：`hy-3d-polygen-flash-image-3.0`  |  档位：固定 8 积分

### 调用参数
```json
{
  "model": "hy-3d-polygen-flash-image-3.0",
  "metadata": {
    "images": [
      {
        "url": "https://seekingliren.oss-cn-hangzhou.aliyuncs.com/admin/uploads/1785809772583-jq2pzivz.jpeg"
      }
    ],
    "face_count": 8000,
    "polygon_type": "triangle"
  }
}
```

### 价格变量核对
| 变量 | 请求值 | 说明 |
|---|---|---|
| images | 1 张 | 本用例计价相关参数 |
| face_count | 8000 | 本用例计价相关参数 |
| polygon_type | triangle | 本用例计价相关参数 |
| 预估积分 | 8 | 适配器 EstimateBilling |

### 预期扣费
| 项目 | 值 |
|---|---|
| 预期 HTTP 状态 | 200 |
| 预期预扣 Quota | **65,760** |
| 预期预扣 USD | $0.1315 |
| 预期预扣 RMB | ¥0.960096 |
| 结算方式 | 按预估积分预扣，成功后按查询返回的实际积分多退少补 |

### 提交结果
| 项目 | 值 |
|---|---|
| HTTP 状态 | 200（预期 200）✅ |
| 耗时 | 0.75s |
| task_id | `task_ADxgc4juVyzApuB8nDNDCPSIoAtdPfLo` |
| request_id | 202612300234581328570008268d9d6Yb6iEkRw |

```json
{
  "model": "hy-3d-polygen-flash-image-3.0",
  "object": "3d.generation",
  "status": "QUEUED",
  "task_id": "task_ADxgc4juVyzApuB8nDNDCPSIoAtdPfLo"
}
```

### 扣费分析（提交时）
| 项目 | Quota | RMB |
|---|---|---|
| 任务首次查询 amount | 65,760 | 0.960096 |
| 消费日志 Quota | 65,760 | 0.960096 |
| **预扣金额** | **65,760** | **¥0.960096** |
| 预期扣减 | 65,760 | ¥0.960096 |
| 预扣是否符合 | ✅ 符合 | — |
| 分组倍率 | 1 | — |

### 任务轮询
| 项目 | 值 |
|---|---|
| 最终状态 | **SUCCESS** |
| 轮询次数 | 3 |
| 完成耗时 | 16.0s |
| progress | 100% |
| 输出文件数 | 3 |
| 查询 credits | 8 |
| 上游实际积分 | 8 |

**模型文件**: glb: https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenflashimage/output/1403774628/e2c7d1dc-816c-4139-8e1d-c48d6b8cc5e1_output.glb  
obj: https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenflashimage/output/1403774628/e2c7d1dc-816c-4139-8e1d-c48d6b8cc5e1_output.obj  
fbx: https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenflashimage/output/1403774628/e2c7d1dc-816c-4139-8e1d-c48d6b8cc5e1_output.fbx

#### 最终结算（多退少补）
| 项目 | Quota | RMB |
|---|---|---|
| 预扣金额 | 65,760 | ¥0.960096 |
| 平台记录最终消费 | 65,760 | **¥0.960096** |
| 按实际用量应付 | 65,760 | ¥0.960096 |
| 差额 | — | ¥0.000000（无差额） |
| 最终扣费是否符合 | ✅ 最终扣费符合预期 | — |

#### 原始上游响应
```json
{
  "created_at": 1798598125,
  "data": [
    {
      "fbx_url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenflashimage/output/1403774628/e2c7d1dc-816c-4139-8e1d-c48d6b8cc5e1_output.fbx",
      "glb_url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenflashimage/output/1403774628/e2c7d1dc-816c-4139-8e1d-c48d6b8cc5e1_output.glb",
      "image_url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenflashimage/output/1403774628/e2c7d1dc-816c-4139-8e1d-c48d6b8cc5e1_output.png",
      "obj_url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenflashimage/output/1403774628/e2c7d1dc-816c-4139-8e1d-c48d6b8cc5e1_output.obj",
      "quads_info": ""
    }
  ],
  "object": "3d_job",
  "request_id": "6a66b0e9-c4ab-4d59-a413-3b8eaa4fbb40",
  "result_credit_consumed": 8,
  "status": "completed"
}
```

#### 网关查询响应
```json
{
  "task_id": "task_ADxgc4juVyzApuB8nDNDCPSIoAtdPfLo",
  "object": "3d.generation",
  "model": "hy-3d-polygen-flash-image-3.0",
  "status": "SUCCESS",
  "progress": "100%",
  "files": [
    {
      "url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenflashimage/output/1403774628/e2c7d1dc-816c-4139-8e1d-c48d6b8cc5e1_output.glb",
      "format": "glb",
      "preview_url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenflashimage/output/1403774628/e2c7d1dc-816c-4139-8e1d-c48d6b8cc5e1_output.png"
    },
    {
      "url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenflashimage/output/1403774628/e2c7d1dc-816c-4139-8e1d-c48d6b8cc5e1_output.obj",
      "format": "obj",
      "preview_url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenflashimage/output/1403774628/e2c7d1dc-816c-4139-8e1d-c48d6b8cc5e1_output.png"
    },
    {
      "url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenflashimage/output/1403774628/e2c7d1dc-816c-4139-8e1d-c48d6b8cc5e1_output.fbx",
      "format": "fbx",
      "preview_url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenflashimage/output/1403774628/e2c7d1dc-816c-4139-8e1d-c48d6b8cc5e1_output.png"
    }
  ],
  "usage": {
    "input_tokens": 0,
    "output_tokens": 0,
    "total_tokens": 0,
    "credits": 8
  },
  "amount": "0.960096",
  "created_at": 1798598125,
  "submit_time": 1798598098,
  "finish_time": 1798598125
}
```

### 消费日志
```json
[
  {
    "id": 4261,
    "user_id": 1,
    "created_at": 1798598098,
    "type": 2,
    "content": "操作 3dGenerate, 计算参数：credits: 8.00",
    "username": "admin",
    "token_name": "开发部署模型测试",
    "model_name": "hy-3d-polygen-flash-image-3.0",
    "quota": 65760,
    "prompt_tokens": 0,
    "completion_tokens": 0,
    "use_time": 0,
    "is_stream": false,
    "channel_id": 25,
    "channel_name": null,
    "token_id": 1,
    "group": "default",
    "ip": "",
    "request_id": "202612300234581328570008268d9d6Yb6iEkRw",
    "other": "{\"group_ratio\":1,\"is_task\":true,\"model_price\":0.01644,\"request_path\":\"/v1/3d/generations\"}"
  }
]
```
