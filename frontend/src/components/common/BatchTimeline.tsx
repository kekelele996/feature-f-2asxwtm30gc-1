import { Alert, Button, Card, Empty, Spin, Tag, Timeline, Typography } from 'antd'
import { ReloadOutlined, LockOutlined } from '@ant-design/icons'
import { AxiosError } from 'axios'
import { useEffect, useState } from 'react'
import { batchAPI, type TimelineEvent } from '../../api'
import { actionLabels, formatDateTime } from '../../utils/format'

interface Props {
  batchId: number
}

const actionColors: Record<string, string> = {
  'batch.created': 'green',
  'batch.updated': 'blue',
  'batch.transitioned': 'orange',
  'inspection.created': 'cyan',
  'inspection.completed': 'purple',
  'inspection.retest_requested': 'volcano',
  'release.decided': 'gold',
}

const entityLabels: Record<string, string> = {
  ProductionBatch: '批次',
  InspectionSample: '检验样本',
}

interface StateSnapshot {
  status?: string
  result?: string
  retestStatus?: string
  holdReason?: string
}

function parseState(raw: string): StateSnapshot | null {
  if (!raw || raw === 'null') return null
  try {
    return JSON.parse(raw) as StateSnapshot
  } catch {
    return null
  }
}

function describeChange(before: StateSnapshot | null, after: StateSnapshot | null): string | null {
  if (!after) return null
  if (!before) {
    if (after.status) return `初始状态：${after.status}`
    if (after.result) return `检验结果：${after.result}`
    return null
  }
  const changes: string[] = []
  if (before.status !== after.status) {
    changes.push(`状态：${before.status || '-'} → ${after.status}`)
  }
  if (before.result !== after.result && after.result) {
    changes.push(`结果：${before.result || '-'} → ${after.result}`)
  }
  if (before.retestStatus !== after.retestStatus && after.retestStatus) {
    changes.push(`复测：${before.retestStatus || '-'} → ${after.retestStatus}`)
  }
  return changes.length > 0 ? changes.join('；') : null
}

export function BatchTimeline({ batchId }: Props) {
  const [events, setEvents] = useState<TimelineEvent[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [forbidden, setForbidden] = useState(false)

  const load = async () => {
    setLoading(true)
    setError(null)
    setForbidden(false)
    try {
      const data = await batchAPI.timeline(batchId)
      setEvents(data)
    } catch (err) {
      if (err instanceof AxiosError && err.response?.status === 403) {
        setForbidden(true)
      } else {
        setError(err instanceof Error ? err.message : '加载时间线失败')
      }
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    void load()
  }, [batchId])

  if (loading) {
    return (
      <section className="detail-section">
        <Typography.Title level={4}>批次追溯时间线</Typography.Title>
        <div style={{ textAlign: 'center', padding: '40px 0' }}>
          <Spin tip="加载时间线..." />
        </div>
      </section>
    )
  }

  if (forbidden) {
    return (
      <section className="detail-section">
        <Typography.Title level={4}>批次追溯时间线</Typography.Title>
        <Alert
          type="warning"
          showIcon
          icon={<LockOutlined />}
          message="无权查看追溯时间线"
          description="批次追溯时间线需要审计读取权限，请联系管理员授权。"
        />
      </section>
    )
  }

  if (error) {
    return (
      <section className="detail-section">
        <Typography.Title level={4}>批次追溯时间线</Typography.Title>
        <Alert
          type="error"
          showIcon
          message="时间线加载失败"
          description={error}
          action={<Button size="small" icon={<ReloadOutlined />} onClick={() => void load()}>重试</Button>}
        />
      </section>
    )
  }

  return (
    <section className="detail-section">
      <Typography.Title level={4}>批次追溯时间线</Typography.Title>
      {events.length === 0 ? (
        <Empty description="暂无追溯事件" image={Empty.PRESENTED_IMAGE_SIMPLE} />
      ) : (
        <Timeline
          items={events.map((event) => {
            const before = parseState(event.beforeState)
            const after = parseState(event.afterState)
            const change = describeChange(before, after)
            const label = actionLabels[event.action] || event.action
            const color = actionColors[event.action] || 'gray'
            const entityLabel = entityLabels[event.entityType] || event.entityType
            return {
              color,
              children: (
                <Card size="small" style={{ marginBottom: 4 }}>
                  <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', gap: 12, flexWrap: 'wrap' }}>
                    <div>
                      <Tag color={color}>{label}</Tag>
                      <Typography.Text strong>{entityLabel} #{event.entityId}</Typography.Text>
                    </div>
                    <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                      {formatDateTime(event.createdAt)}
                    </Typography.Text>
                  </div>
                  <div style={{ marginTop: 8, fontSize: 13, color: '#5a6a66' }}>
                    <span>操作人：{event.actorName || `用户#${event.actorId}` || '系统'}</span>
                    <span style={{ marginLeft: 16 }}>请求ID：<Typography.Text code style={{ fontSize: 12 }}>{event.requestId}</Typography.Text></span>
                  </div>
                  {change && (
                    <div style={{ marginTop: 6, fontSize: 13, color: '#1d2927' }}>
                      {change}
                    </div>
                  )}
                </Card>
              ),
            }
          })}
        />
      )}
    </section>
  )
}
