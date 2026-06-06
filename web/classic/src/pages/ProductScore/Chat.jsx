/*
Copyright (C) 2025 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/

import React, { useEffect, useMemo, useRef, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import {
  Button,
  Card,
  Empty,
  Select,
  Space,
  Spin,
  Tag,
  TextArea,
  Typography,
} from '@douyinfe/semi-ui';
import { IconRefresh, IconSend } from '@douyinfe/semi-icons';
import { API, authHeader, showError, timestamp2string } from '../../helpers';
import MarkdownRenderer from '../../components/common/markdown/MarkdownRenderer';

const { Text, Title } = Typography;

const withAuth = (config = {}) => ({
  ...config,
  headers: {
    ...authHeader(),
    ...(config.headers || {}),
  },
});

function unwrapPageItems(payload) {
  if (Array.isArray(payload)) return payload;
  return payload?.items || payload?.data || payload?.records || [];
}

function formatScore(value) {
  if (value === undefined || value === null || Number(value) === 0) return '-';
  return Number(value).toFixed(1);
}

const timelineEventConfig = {
  product_created: { label: '产品会话创建', color: 'violet' },
  input_completed: { label: 'AI智能补全', color: 'cyan' },
  score_report: { label: 'AI评分报告摘要', color: 'orange' },
};

function getTimelineEvent(message) {
  const eventType = message?.metadata?.event_type;
  return eventType ? timelineEventConfig[eventType] : null;
}

function ProductScoreChat() {
  const { id } = useParams();
  const navigate = useNavigate();
  const listRef = useRef(null);
  const [product, setProduct] = useState(null);
  const [report, setReport] = useState(null);
  const [messages, setMessages] = useState([]);
  const [models, setModels] = useState([]);
  const [selectedModel, setSelectedModel] = useState('');
  const [input, setInput] = useState('');
  const [loading, setLoading] = useState(false);
  const [sending, setSending] = useState(false);

  const modelOptions = useMemo(
    () => models.map((model) => ({ label: model, value: model })),
    [models],
  );

  const loadModels = async () => {
    try {
      const res = await API.get('/api/user/models', withAuth());
      const { success, data, message } = res.data || {};
      if (!success) {
        showError(message || '获取模型失败');
        return;
      }
      const nextModels = Array.isArray(data) ? data : [];
      setModels(nextModels);
      if (!selectedModel && nextModels.length > 0) {
        setSelectedModel(nextModels[0]);
      }
    } catch (error) {
      showError(error.message || '获取模型失败');
    }
  };

  const loadProduct = async () => {
    const res = await API.get(`/api/productscore/products/${id}`, withAuth());
    const { success, data, message } = res.data || {};
    if (!success) {
      showError(message || '获取产品失败');
      return;
    }
    setProduct(data);
  };

  const loadReport = async () => {
    try {
      const res = await API.get(`/api/productscore/products/${id}/report`, {
        skipErrorHandler: true,
        ...withAuth(),
      });
      const { success, data } = res.data || {};
      setReport(success ? data : null);
    } catch (_error) {
      setReport(null);
    }
  };

  const loadMessages = async () => {
    const res = await API.get(`/api/productscore/products/${id}/messages`, {
      params: { p: 1, size: 500 },
      ...withAuth(),
    });
    const { success, data, message } = res.data || {};
    if (!success) {
      showError(message || '获取会话失败');
      return;
    }
    setMessages(unwrapPageItems(data));
  };

  const loadAll = async () => {
    setLoading(true);
    try {
      await Promise.all([loadProduct(), loadReport(), loadMessages()]);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadModels();
    loadAll();
  }, [id]);

  useEffect(() => {
    const node = listRef.current;
    if (node) node.scrollTop = node.scrollHeight;
  }, [messages.length]);

  const sendMessage = async () => {
    const content = input.trim();
    if (!content || sending) return;
    if (!selectedModel) {
      showError('请先选择会话模型');
      return;
    }

    setSending(true);
    try {
      const res = await API.post(
        `/api/productscore/products/${id}/messages`,
        {
          model: selectedModel,
          role: 'user',
          content,
        },
        withAuth(),
      );
      const { success, message } = res.data || {};
      if (!success) {
        showError(message || '发送失败');
        return;
      }
      setInput('');
      await loadMessages();
    } catch (error) {
      showError(error.message || '发送失败');
    } finally {
      setSending(false);
    }
  };

  const handleKeyDown = (event) => {
    if (event.key === 'Enter' && !event.shiftKey) {
      event.preventDefault();
      sendMessage();
    }
  };

  return (
    <div style={{ paddingTop: 56, height: '100%', display: 'flex', flexDirection: 'column', gap: 16 }}>
      <Card>
        <div
          style={{
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            gap: 16,
            flexWrap: 'wrap',
          }}
        >
          <Space>
            <Button onClick={() => navigate('/console/product-score')}>返回</Button>
            <div>
              <Title heading={4} style={{ margin: 0 }}>
                {product?.name || '产品会话'}
              </Title>
              <Text type='tertiary'>
                {[product?.platform, product?.category, product?.target_market]
                  .filter(Boolean)
                  .join(' / ') || '围绕评分报告继续讨论'}
              </Text>
              {product?.product_conversation_id ? (
                <div>
                  <Text type='tertiary' size='small'>
                    会话 {product.product_conversation_id}
                  </Text>
                </div>
              ) : null}
            </div>
          </Space>
          <Space wrap>
            {report ? (
              <>
                <Tag color='blue'>评分 {formatScore(report.weighted_score || report.total_score)}</Tag>
                {report.grade ? <Tag>{report.grade}</Tag> : null}
                {report.verdict ? <Tag color='green'>{report.verdict}</Tag> : null}
              </>
            ) : null}
            <Select
              placeholder='选择模型'
              style={{ width: 280 }}
              value={selectedModel}
              optionList={modelOptions}
              filter
              onChange={setSelectedModel}
            />
            <Button icon={<IconRefresh />} onClick={loadAll}>
              刷新
            </Button>
          </Space>
        </div>
      </Card>

      <div
        style={{
          display: 'grid',
          gridTemplateColumns: 'minmax(0, 1fr) 360px',
          gap: 16,
          flex: 1,
          minHeight: 0,
        }}
      >
        <Card bodyStyle={{ height: '100%', display: 'flex', flexDirection: 'column', padding: 0 }}>
          <Spin spinning={loading}>
            <div
              ref={listRef}
              style={{
                height: 'calc(100vh - 298px)',
                minHeight: 360,
                overflow: 'auto',
                padding: 20,
                background: 'var(--semi-color-bg-0)',
              }}
            >
              {messages.length === 0 ? (
                <Empty description='暂无会话消息' />
              ) : (
                <Space vertical align='start' style={{ width: '100%' }} spacing={16}>
                  {messages.map((message) => {
                    const isAssistant = message.role === 'assistant';
                    const timelineEvent = getTimelineEvent(message);
                    return (
                      <div
                        key={message.id}
                        style={{
                          width: '100%',
                          display: 'flex',
                          justifyContent: timelineEvent
                            ? 'center'
                            : isAssistant
                              ? 'flex-start'
                              : 'flex-end',
                        }}
                      >
                        <div
                          style={{
                            width: timelineEvent ? '100%' : undefined,
                            maxWidth: timelineEvent ? '100%' : '78%',
                            border: '1px solid var(--semi-color-border)',
                            borderRadius: 8,
                            padding: 12,
                            background: timelineEvent
                              ? 'var(--semi-color-fill-0)'
                              : isAssistant
                              ? 'var(--semi-color-bg-1)'
                              : 'var(--semi-color-primary-light-default)',
                          }}
                        >
                          <Space style={{ marginBottom: 8 }}>
                            <Tag
                              color={timelineEvent?.color || (isAssistant ? 'green' : 'blue')}
                              size='small'
                            >
                              {timelineEvent?.label || (isAssistant ? 'AI' : '我')}
                            </Tag>
                            <Text type='tertiary' size='small'>
                              {message.created_time ? timestamp2string(message.created_time) : ''}
                            </Text>
                          </Space>
                          {isAssistant ? (
                            <MarkdownRenderer content={message.content || ''} />
                          ) : (
                            <div style={{ whiteSpace: 'pre-wrap' }}>{message.content}</div>
                          )}
                        </div>
                      </div>
                    );
                  })}
                </Space>
              )}
            </div>
          </Spin>

          <div
            style={{
              borderTop: '1px solid var(--semi-color-border)',
              padding: 12,
              display: 'flex',
              gap: 10,
              alignItems: 'flex-end',
            }}
          >
            <TextArea
              autosize={{ minRows: 2, maxRows: 5 }}
              placeholder='继续和 AI 讨论这个产品...'
              value={input}
              onChange={setInput}
              onKeyDown={handleKeyDown}
              style={{ flex: 1 }}
            />
            <Button
              theme='solid'
              type='primary'
              icon={<IconSend />}
              loading={sending}
              onClick={sendMessage}
            >
              发送
            </Button>
          </div>
        </Card>

        <Card
          title='评分上下文'
          bodyStyle={{
            height: 'calc(100vh - 230px)',
            overflow: 'auto',
          }}
        >
          {report ? (
            <MarkdownRenderer
              content={report.report_markdown || report.summary || '暂无报告内容'}
            />
          ) : (
            <Empty description='暂无评分报告' />
          )}
        </Card>
      </div>
    </div>
  );
}

export default ProductScoreChat;
