# 11. hy-3d-polygen-image-3.0 图生低模

> 本文件由 `tokenhub_3d_billing_batch_20261230.js` 生成。价格见 [3D模型价格配置说明.md](../../../渠道模型价格配置说明/3D模型价格配置说明.md)。

> 执行时间：2026/12/30 10:34:57  |  模型：`hy-3d-polygen-image-3.0`  |  档位：固定 10 积分

### 调用参数
```json
{
  "model": "hy-3d-polygen-image-3.0",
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
| 预估积分 | 10 | 适配器 EstimateBilling |

### 预期扣费
| 项目 | 值 |
|---|---|
| 预期 HTTP 状态 | 200 |
| 预期预扣 Quota | **82,200** |
| 预期预扣 USD | $0.1644 |
| 预期预扣 RMB | ¥1.200120 |
| 结算方式 | 按预估积分预扣，成功后按查询返回的实际积分多退少补 |

### 提交结果
| 项目 | 值 |
|---|---|
| HTTP 状态 | 200（预期 200）✅ |
| 耗时 | 8.13s |
| task_id | `task_wzF6D7uTKKu04xRZyqO7Ci3iEusbqOit` |
| request_id | 202612300234576314820008268d9d68NvMh9dF |

```json
{
  "model": "hy-3d-polygen-image-3.0",
  "object": "3d.generation",
  "status": "QUEUED",
  "task_id": "task_wzF6D7uTKKu04xRZyqO7Ci3iEusbqOit"
}
```

### 扣费分析（提交时）
| 项目 | Quota | RMB |
|---|---|---|
| 任务首次查询 amount | 82,200 | 1.200120 |
| 消费日志 Quota | 82,200 | 1.200120 |
| **预扣金额** | **82,200** | **¥1.200120** |
| 预期扣减 | 82,200 | ¥1.200120 |
| 预扣是否符合 | ✅ 符合 | — |
| 分组倍率 | 1 | — |

### 任务轮询
| 项目 | 值 |
|---|---|
| 最终状态 | **SUCCESS** |
| 轮询次数 | 4 |
| 完成耗时 | 24.4s |
| progress | 100% |
| 输出文件数 | 3 |
| 查询 credits | 10 |
| 上游实际积分 | 10 |

**模型文件**: glb: https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenimage/output/1403774628/7e56df9c-57b7-41be-aa8c-cd2c4fe70b47_output.glb  
obj: https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenimage/output/1403774628/7e56df9c-57b7-41be-aa8c-cd2c4fe70b47_output.obj  
fbx: https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenimage/output/1403774628/7e56df9c-57b7-41be-aa8c-cd2c4fe70b47_output.fbx

#### 最终结算（多退少补）
| 项目 | Quota | RMB |
|---|---|---|
| 预扣金额 | 82,200 | ¥1.200120 |
| 平台记录最终消费 | 82,200 | **¥1.200120** |
| 按实际用量应付 | 82,200 | ¥1.200120 |
| 差额 | — | ¥0.000000（无差额） |
| 最终扣费是否符合 | ✅ 最终扣费符合预期 | — |

#### 原始上游响应
```json
{
  "created_at": 1798598130,
  "data": [
    {
      "fbx_url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenimage/output/1403774628/7e56df9c-57b7-41be-aa8c-cd2c4fe70b47_output.fbx",
      "glb_url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenimage/output/1403774628/7e56df9c-57b7-41be-aa8c-cd2c4fe70b47_output.glb",
      "image_url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenimage/output/1403774628/7e56df9c-57b7-41be-aa8c-cd2c4fe70b47_output.png",
      "obj_url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenimage/output/1403774628/7e56df9c-57b7-41be-aa8c-cd2c4fe70b47_output.obj",
      "quads_info": ""
    }
  ],
  "object": "3d_job",
  "request_id": "f43d9ebc-3e8e-41f0-a4a2-cf29ec4d1cc3",
  "result_credit_consumed": 10,
  "status": "completed"
}
```

#### 网关查询响应
```json
{
  "task_id": "task_wzF6D7uTKKu04xRZyqO7Ci3iEusbqOit",
  "object": "3d.generation",
  "model": "hy-3d-polygen-image-3.0",
  "status": "SUCCESS",
  "progress": "100%",
  "files": [
    {
      "url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenimage/output/1403774628/7e56df9c-57b7-41be-aa8c-cd2c4fe70b47_output.glb",
      "format": "glb",
      "preview_url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenimage/output/1403774628/7e56df9c-57b7-41be-aa8c-cd2c4fe70b47_output.png"
    },
    {
      "url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenimage/output/1403774628/7e56df9c-57b7-41be-aa8c-cd2c4fe70b47_output.obj",
      "format": "obj",
      "preview_url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenimage/output/1403774628/7e56df9c-57b7-41be-aa8c-cd2c4fe70b47_output.png"
    },
    {
      "url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenimage/output/1403774628/7e56df9c-57b7-41be-aa8c-cd2c4fe70b47_output.fbx",
      "format": "fbx",
      "preview_url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenimage/output/1403774628/7e56df9c-57b7-41be-aa8c-cd2c4fe70b47_output.png"
    }
  ],
  "usage": {
    "input_tokens": 0,
    "output_tokens": 0,
    "total_tokens": 0,
    "credits": 10
  },
  "amount": "1.200120",
  "created_at": 1798598130,
  "submit_time": 1798598105,
  "finish_time": 1798598130
}
```

### 消费日志
```json
[
  {
    "id": 4265,
    "user_id": 1,
    "created_at": 1798598105,
    "type": 2,
    "content": "操作 3dGenerate, 计算参数：credits: 10.00",
    "username": "admin",
    "token_name": "开发部署模型测试",
    "model_name": "hy-3d-polygen-image-3.0",
    "quota": 82200,
    "prompt_tokens": 0,
    "completion_tokens": 0,
    "use_time": 0,
    "is_stream": false,
    "channel_id": 25,
    "channel_name": null,
    "token_id": 1,
    "group": "default",
    "ip": "",
    "request_id": "202612300234576314820008268d9d68NvMh9dF",
    "other": "{\"group_ratio\":1,\"is_task\":true,\"model_price\":0.01644,\"request_path\":\"/v1/3d/generations\"}"
  }
]
```
