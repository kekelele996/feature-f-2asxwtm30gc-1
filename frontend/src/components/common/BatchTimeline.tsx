import { ReloadOutlined } from '@ant-design/icons'
import { Alert, Button, Empty, Skeleton, Tag, Timeline, Typography } from 'antd'
import { useCallback, useEffect, useState } from 'react'
import { batchAPI } from '../../api'
import type { TimelineEvent } from '../../types/domain'
import { actionLabels, formatDateTime } from '../../utils/format'

const categoryMeta: Record<string, { color: string; label: string }> = {
  production: { color: 'blue', label: '生产' },
  inspection: { color: 'gold', label: '检验' },
  release: { color: 'green', label: '放行' },
  other: { color: 'gray', label: '其他' },
}

function StatusChange({ from, to }: { from?: string; to?: string }) {
  if (!from && !to) return null
  return (
    <Typography.Text type="secondary" className="cell-subtitle">
      状态：{from || '—'} → {to || '—'}
    </Typography.Text>
  )
}

export function BatchTimeline({ batchId, canView }: { batchId: number; canView: boolean }) {
  const [events, setEvents] = useState<TimelineEvent[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  const load = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const timeline = await batchAPI.timeline(batchId)
      setEvents(timeline.events)
    } catch {
      setError('时间线加载失败，请稍后重试')
    } finally {
      setLoading(false)
    }
  }, [batchId])

  useEffect(() => { if (canView) void load(); else setLoading(false) }, [canView, load])

  return (
    <section className="detail-section">
      <div className="panel-heading">
        <Typography.Title level={4}>批次追溯时间线</Typography.Title>
        {canView && <Button size="small" icon={<ReloadOutlined />} onClick={() => void load()} loading={loading}>刷新</Button>}
      </div>
      {!canView
        ? <Alert type="info" showIcon message="需要审计读取权限才能查看批次追溯时间线" />
        : error
          ? <Alert type="error" showIcon message={error} action={<Button size="small" onClick={() => void load()}>重试</Button>} />
          : loading
            ? <Skeleton active paragraph={{ rows: 4 }} />
            : events.length === 0
              ? <Empty description="暂无追溯事件" image={Empty.PRESENTED_IMAGE_SIMPLE} />
              : (
                <Timeline
                  items={events.map((event) => {
                    const meta = categoryMeta[event.category] || categoryMeta.other
                    return {
                      color: meta.color,
                      children: (
                        <div>
                          <Typography.Text strong>{actionLabels[event.action] || event.action}</Typography.Text>
                          <Tag color={meta.color} style={{ marginLeft: 8 }}>{meta.label}</Tag>
                          <StatusChange from={event.fromStatus} to={event.toStatus} />
                          <Typography.Text type="secondary" className="cell-subtitle">
                            {formatDateTime(event.occurredAt)} · {event.actorName || '系统'} · 请求 {event.requestId || '-'}
                          </Typography.Text>
                        </div>
                      ),
                    }
                  })}
                />
              )}
    </section>
  )
}
