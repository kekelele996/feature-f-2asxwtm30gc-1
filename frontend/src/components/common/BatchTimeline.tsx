import { ArrowRightOutlined, ReloadOutlined } from '@ant-design/icons'
import { Alert, Button, Collapse, Space, Spin, Tag, Timeline, Typography } from 'antd'
import axios from 'axios'
import { useCallback, useEffect, useState } from 'react'
import { batchAPI } from '../../api'
import type { BatchTimeline as BatchTimelineData, TimelineEvent } from '../../types/domain'
import { actionLabels, formatDateTime } from '../../utils/format'
import { BatchStatusBadge } from './BatchStatusBadge'
import { EmptyState } from './EmptyState'
import { StatusBadge } from './StatusBadge'

const categoryColors: Record<string, string> = { batch: 'blue', inspection: 'gold', release: 'green' }
const categoryLabels: Record<string, string> = { batch: '批次', inspection: '检验', release: '放行' }

const pretty = (value?: string) => {
  if (!value) return '-'
  try {
    return JSON.stringify(JSON.parse(value), null, 2)
  } catch {
    return value
  }
}

const errorDescription = (error: unknown) => {
  if (axios.isAxiosError(error)) {
    const message = (error.response?.data as { error?: { message?: string } } | undefined)?.error?.message
    if (message) return message
  }
  return '时间线加载失败，请稍后重试'
}

export function BatchTimeline({ batchId }: { batchId: number }) {
  const [data, setData] = useState<BatchTimelineData | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string>()

  const load = useCallback(async () => {
    setLoading(true)
    setError(undefined)
    try {
      setData(await batchAPI.timeline(batchId))
    } catch (err) {
      setError(errorDescription(err))
    } finally {
      setLoading(false)
    }
  }, [batchId])

  useEffect(() => {
    void load()
  }, [load])

  if (loading) {
    return <div className="timeline-state"><Spin tip="加载追溯时间线"><div className="timeline-state-placeholder" /></Spin></div>
  }
  if (error) {
    return (
      <Alert
        type="error"
        showIcon
        message="批次追溯时间线加载失败"
        description={error}
        action={<Button size="small" icon={<ReloadOutlined />} onClick={() => void load()}>重试</Button>}
      />
    )
  }
  if (!data || data.events.length === 0) {
    return <EmptyState title="暂无追溯事件，批次创建、检验与放行的操作记录将按时间在此展示" />
  }

  return (
    <Timeline
      items={data.events.map((event) => ({
        key: event.id,
        color: categoryColors[event.category] || 'gray',
        children: <TimelineEventItem event={event} />,
      }))}
    />
  )
}

function TimelineEventItem({ event }: { event: TimelineEvent }) {
  const hasSnapshot = Boolean(event.beforeState || event.afterState)
  return (
    <div className="timeline-event">
      <div className="timeline-event-title">
        <Space size={6} wrap>
          <Typography.Text strong>{actionLabels[event.action] || event.action}</Typography.Text>
          <Tag color={categoryColors[event.category] || 'default'}>{categoryLabels[event.category] || event.category}</Tag>
          {event.sampleCode && <Tag>{event.sampleCode}</Tag>}
        </Space>
      </div>
      <div className="timeline-event-change">
        {event.category !== 'inspection' && event.statusTo && (
          <Space size={4}>
            <Typography.Text type="secondary">批次状态</Typography.Text>
            {event.statusFrom && (
              <>
                <BatchStatusBadge status={event.statusFrom} />
                <ArrowRightOutlined />
              </>
            )}
            <BatchStatusBadge status={event.statusTo} />
          </Space>
        )}
        {event.category === 'inspection' && (
          <Space size={12} wrap>
            {event.resultTo && (
              <Space size={4}>
                <Typography.Text type="secondary">检验结果</Typography.Text>
                {event.resultFrom && event.resultFrom !== event.resultTo && (
                  <>
                    <StatusBadge value={event.resultFrom} />
                    <ArrowRightOutlined />
                  </>
                )}
                <StatusBadge value={event.resultTo} />
              </Space>
            )}
            {event.retestTo && event.retestTo !== 'none' && (
              <Space size={4}>
                <Typography.Text type="secondary">复测</Typography.Text>
                {event.retestFrom && event.retestFrom !== 'none' && event.retestFrom !== event.retestTo && (
                  <>
                    <StatusBadge value={event.retestFrom} />
                    <ArrowRightOutlined />
                  </>
                )}
                <StatusBadge value={event.retestTo} />
              </Space>
            )}
          </Space>
        )}
      </div>
      <Typography.Text type="secondary" className="timeline-event-meta">
        {formatDateTime(event.occurredAt)} · {event.actorName || '系统'} · 请求 ID
        <Typography.Text copyable={{ text: event.requestId }} className="timeline-request-id">{event.requestId}</Typography.Text>
      </Typography.Text>
      {hasSnapshot && (
        <Collapse
          ghost
          size="small"
          items={[{
            key: 'snapshot',
            label: '前后状态快照',
            children: (
              <Space direction="vertical" size={8} style={{ width: '100%' }}>
                <div>
                  <Typography.Text type="secondary">变更前</Typography.Text>
                  <pre className="json-state">{pretty(event.beforeState)}</pre>
                </div>
                <div>
                  <Typography.Text type="secondary">变更后</Typography.Text>
                  <pre className="json-state">{pretty(event.afterState)}</pre>
                </div>
              </Space>
            ),
          }]}
        />
      )}
    </div>
  )
}
