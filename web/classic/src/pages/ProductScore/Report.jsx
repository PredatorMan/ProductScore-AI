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

import React, { useEffect, useMemo, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import {
  Button,
  Card,
  Empty,
  Space,
  Spin,
  Table,
  Tag,
  Typography,
} from '@douyinfe/semi-ui';
import { API, authHeader, showError } from '../../helpers';
import MarkdownRenderer from '../../components/common/markdown/MarkdownRenderer';
import { formatScore } from './utils';

const { Text, Title } = Typography;

const withAuth = (config = {}) => ({
  ...config,
  headers: {
    ...authHeader(),
    ...(config.headers || {}),
  },
});

const layerLabels = {
  p0: 'P0 一票否决',
  p1: 'P1 竞争力',
  expansion: '扩展深度',
  capital: '资金效率',
  blindspots: '盲区直击',
};

function ProductScoreReport() {
  const { id } = useParams();
  const navigate = useNavigate();
  const [product, setProduct] = useState(null);
  const [report, setReport] = useState(null);
  const [loading, setLoading] = useState(false);

  const loadAll = async () => {
    setLoading(true);
    try {
      const [productRes, reportRes] = await Promise.all([
        API.get(`/api/productscore/products/${id}`, withAuth()),
        API.get(
          `/api/productscore/products/${id}/report`,
          withAuth({ skipErrorHandler: true }),
        ),
      ]);
      if (productRes.data?.success) {
        setProduct(productRes.data.data);
      }
      if (reportRes.data?.success) {
        setReport(reportRes.data.data);
      } else {
        setReport(null);
      }
    } catch (error) {
      showError(error.message || '获取报告失败');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadAll();
  }, [id]);

  const layerCards = useMemo(() => {
    const scores = report?.layer_scores || {};
    return Object.keys(layerLabels).map((key) => ({
      key,
      label: layerLabels[key],
      ...(scores[key] || {}),
    }));
  }, [report]);

  const dimensionColumns = [
    { title: '层级', dataIndex: 'layer', width: 90 },
    { title: '维度', dataIndex: 'name', width: 180 },
    {
      title: '分数',
      dataIndex: 'score',
      width: 90,
      render: (value) => formatScore(value),
    },
    {
      title: '风险',
      dataIndex: 'risk',
      width: 220,
      render: (value, record) => (
        <Space spacing={6} wrap>
          {record.veto_hit ? <Tag color='red'>一票风险</Tag> : null}
          <Text ellipsis={{ showTooltip: true }} style={{ maxWidth: 180 }}>{value || '-'}</Text>
        </Space>
      ),
    },
    {
      title: '理由',
      dataIndex: 'reason',
      render: (value) => <Text ellipsis={{ showTooltip: true }} style={{ maxWidth: 360 }}>{value || '-'}</Text>,
    },
    {
      title: '建议',
      dataIndex: 'suggestion',
      render: (value) => <Text ellipsis={{ showTooltip: true }} style={{ maxWidth: 360 }}>{value || '-'}</Text>,
    },
  ];

  return (
    <div style={{ paddingTop: 56, display: 'flex', flexDirection: 'column', gap: 16 }}>
      <Card>
        <div style={{ display: 'flex', justifyContent: 'space-between', gap: 16, flexWrap: 'wrap' }}>
          <Space>
            <Button onClick={() => navigate('/console/product-score')}>返回</Button>
            <div>
              <Title heading={4} style={{ margin: 0 }}>
                {product?.name || '评分报告'}
              </Title>
              <Text type='tertiary'>五层链路评分、28维明细和 AI 分析建议</Text>
            </div>
          </Space>
          {report ? (
            <Space wrap>
              <Tag color='blue'>总分 {formatScore(report.weighted_score || report.total_score)}</Tag>
              {report.grade ? <Tag>{report.grade}</Tag> : null}
              {report.verdict ? <Tag color={report.verdict === 'go' ? 'green' : 'orange'}>{report.verdict}</Tag> : null}
              {report.p0_status ? <Tag color={report.p0_status === 'passed' ? 'green' : 'red'}>{report.p0_status}</Tag> : null}
            </Space>
          ) : null}
        </div>
      </Card>

      <Spin spinning={loading}>
        {!report ? (
          <Card>
            <Empty description='暂无评分报告，请先在产品表格中点击 AI评分' />
          </Card>
        ) : (
          <Space vertical align='start' spacing={16} style={{ width: '100%' }}>
            <div style={{ display: 'grid', gridTemplateColumns: 'repeat(5, minmax(0, 1fr))', gap: 12, width: '100%' }}>
              {layerCards.map((layer) => (
                <Card key={layer.key} bodyStyle={{ padding: 16 }}>
                  <Text type='tertiary'>{layer.label}</Text>
                  <Title heading={3} style={{ margin: '6px 0' }}>
                    {formatScore(layer.normalized)}
                  </Title>
                  <Text type='tertiary'>
                    原始 {formatScore(layer.score)} / {layer.max || '-'}，贡献 {formatScore(layer.contribution)}
                  </Text>
                </Card>
              ))}
            </div>

            <Card style={{ width: '100%' }}>
              <Space vertical align='start' style={{ width: '100%' }}>
                <Title heading={5} style={{ margin: 0 }}>AI总结</Title>
                <Text>{report.short_summary || report.summary}</Text>
                <Text type='tertiary'>{report.summary}</Text>
              </Space>
            </Card>

            <Card title='利润模型' style={{ width: '100%' }}>
              <div style={{ display: 'grid', gridTemplateColumns: 'repeat(4, minmax(0, 1fr))', gap: 12 }}>
                {Object.entries(report.profit_model || {}).map(([key, value]) => (
                  <div key={key} style={{ border: '1px solid var(--semi-color-border)', borderRadius: 6, padding: 10 }}>
                    <Text type='tertiary'>{key}</Text>
                    <div><Text strong>{String(value)}</Text></div>
                  </div>
                ))}
                {Object.keys(report.profit_model || {}).length === 0 ? <Empty description='暂无利润模型' /> : null}
              </div>
            </Card>

            <Card title='28维完整评分表' bodyStyle={{ padding: 0 }} style={{ width: '100%' }}>
              <Table
                rowKey={(record) => record.key || record.name}
                columns={dimensionColumns}
                dataSource={report.dimension_scores || []}
                pagination={false}
                scroll={{ x: 1100 }}
              />
            </Card>

            <Card title='AI完整分析' style={{ width: '100%' }}>
              <MarkdownRenderer content={report.report_markdown || report.summary || ''} />
            </Card>
          </Space>
        )}
      </Spin>
    </div>
  );
}

export default ProductScoreReport;
