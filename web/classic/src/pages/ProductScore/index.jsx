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
import { useNavigate } from 'react-router-dom';
import {
  Button,
  Card,
  Empty,
  Input,
  Modal,
  Select,
  Space,
  Spin,
  Table,
  Tag,
  TextArea,
  Typography,
} from '@douyinfe/semi-ui';
import {
  IconBolt,
  IconEdit,
  IconFile,
  IconPlus,
  IconRefresh,
} from '@douyinfe/semi-icons';
import { API, authHeader, showError, showSuccess, timestamp2string } from '../../helpers';
import {
  formatScore,
  getLayerScore,
  unwrapPageItems,
} from './utils';

const { Text, Title } = Typography;

const withAuth = (config = {}) => ({
  ...config,
  headers: {
    ...authHeader(),
    ...(config.headers || {}),
  },
});

const emptyProductForm = {
  name: '',
  source_url: '',
  image_url: '',
  platform: '',
  category: '',
  target_market: '',
  notes: '',
};

function isScored(product) {
  return (
    Boolean(product?.grade) ||
    Boolean(product?.verdict) ||
    Number(product?.weighted_score || product?.total_score || 0) > 0
  );
}

function ProductScore() {
  const navigate = useNavigate();
  const [products, setProducts] = useState([]);
  const [models, setModels] = useState([]);
  const [selectedModel, setSelectedModel] = useState('');
  const [productForm, setProductForm] = useState(emptyProductForm);
  const [loading, setLoading] = useState(false);
  const [creating, setCreating] = useState(false);
  const [scoringId, setScoringId] = useState(null);
  const [addModalVisible, setAddModalVisible] = useState(false);
  const [quickAIProduct, setQuickAIProduct] = useState(null);
  const [quickAIInput, setQuickAIInput] = useState('');
  const [quickAIWorking, setQuickAIWorking] = useState(false);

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

  const loadProducts = async () => {
    setLoading(true);
    try {
      const res = await API.get('/api/productscore/products', {
        params: { p: 1, size: 100 },
        ...withAuth(),
      });
      const { success, data, message } = res.data || {};
      if (!success) {
        showError(message || '获取产品失败');
        return;
      }
      setProducts(unwrapPageItems(data));
    } catch (error) {
      showError(error.message || '获取产品失败');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadModels();
    loadProducts();
  }, []);

  const updateForm = (field, value) => {
    setProductForm((prev) => ({ ...prev, [field]: value }));
  };

  const createProduct = async () => {
    const hasAnyInput = Object.values(productForm).some((value) => String(value || '').trim());
    if (!hasAnyInput) {
      showError('请至少填写产品名称、链接、图片或备注');
      return;
    }

    setCreating(true);
    try {
      const res = await API.post(
        '/api/productscore/products',
        {
          name: productForm.name.trim(),
          source_url: productForm.source_url.trim(),
          url: productForm.source_url.trim(),
          image_url: productForm.image_url.trim(),
          platform: productForm.platform.trim(),
          category: productForm.category.trim(),
          target_market: productForm.target_market.trim(),
          notes: productForm.notes.trim(),
        },
        withAuth(),
      );
      const { success, data, message } = res.data || {};
      if (!success) {
        showError(message || '添加产品失败');
        return;
      }
      showSuccess('产品已添加');
      setProductForm(emptyProductForm);
      setAddModalVisible(false);
      await loadProducts();
      if (data?.id) {
        navigate(`/console/product-score/${data.id}/info`);
      }
    } catch (error) {
      showError(error.message || '添加产品失败');
    } finally {
      setCreating(false);
    }
  };

  const openQuickAI = (product) => {
    setQuickAIProduct(product);
    setQuickAIInput([product.name, product.source_url || product.url, product.image_url, product.notes]
      .filter(Boolean)
      .join('\n'));
  };

  const completeInputWithAI = async () => {
    if (!quickAIProduct || !selectedModel) {
      showError('请先选择模型');
      return;
    }
    setQuickAIWorking(true);
    try {
      const res = await API.post(
        `/api/productscore/products/${quickAIProduct.id}/input/ai-complete`,
        {
          model: selectedModel,
          content: quickAIInput,
        },
        withAuth(),
      );
      const { success, message } = res.data || {};
      if (!success) {
        showError(message || 'AI智能输入失败');
        return;
      }
      showSuccess('产品信息已由 AI 补全，请进入产品信息页确认');
      setQuickAIProduct(null);
      setQuickAIInput('');
      await loadProducts();
    } catch (error) {
      showError(error.message || 'AI智能输入失败');
    } finally {
      setQuickAIWorking(false);
    }
  };

  const scoreProduct = async (product) => {
    if (!selectedModel) {
      showError('请先选择评分模型');
      return;
    }

    setScoringId(product.id);
    try {
      const res = await API.post(
        `/api/productscore/products/${product.id}/score`,
        {
          model: selectedModel,
        },
        withAuth(),
      );
      const { success, message } = res.data || {};
      if (!success) {
        showError(message || 'AI评分失败');
        return;
      }
      showSuccess('AI评分完成');
      await loadProducts();
    } catch (error) {
      showError(error.message || 'AI评分失败');
    } finally {
      setScoringId(null);
    }
  };

  const columns = [
    {
      title: '产品',
      dataIndex: 'name',
      width: 260,
      fixed: 'left',
      render: (text, record) => (
        <div style={{ minWidth: 220 }}>
          <Text strong>{text}</Text>
          <div style={{ color: 'var(--semi-color-text-2)', fontSize: 12 }}>
            {[record.platform, record.category, record.target_market]
              .filter(Boolean)
              .join(' / ') || '未填写平台和类目'}
          </div>
          {record.source_url || record.url ? (
            <a href={record.source_url || record.url} target='_blank' rel='noreferrer'>
              产品链接
            </a>
          ) : null}
        </div>
      ),
    },
    { title: 'P0', width: 82, render: (_text, record) => getLayerScore(record, 'p0_score') },
    { title: 'P1', width: 82, render: (_text, record) => getLayerScore(record, 'p1_score') },
    { title: '扩展', width: 82, render: (_text, record) => getLayerScore(record, 'expansion_score') },
    { title: '资金', width: 82, render: (_text, record) => getLayerScore(record, 'capital_score') },
    { title: '盲区', width: 82, render: (_text, record) => getLayerScore(record, 'blindspot_score') },
    {
      title: '总分',
      width: 110,
      render: (_text, record) => (
        <Space spacing={6}>
          <Text strong>{formatScore(record.weighted_score || record.total_score)}</Text>
          {record.grade ? <Tag size='small'>{record.grade}</Tag> : null}
        </Space>
      ),
    },
    {
      title: 'AI总结',
      dataIndex: 'ai_summary',
      width: 180,
      render: (text, record) => (
        <Space spacing={6} wrap>
          {text ? <Tag color='blue'>{text}</Tag> : <Text type='tertiary'>未评分</Text>}
          {record.p0_status ? <Tag color={record.p0_status === 'passed' ? 'green' : 'red'}>{record.p0_status}</Tag> : null}
        </Space>
      ),
    },
    {
      title: '更新时间',
      dataIndex: 'updated_time',
      width: 170,
      render: (text) => (text ? timestamp2string(text) : '-'),
    },
    {
      title: '操作',
      width: 360,
      fixed: 'right',
      render: (_text, record) => (
        <div
          style={{
            display: 'grid',
            gridTemplateColumns: '96px 96px 76px',
            gap: 6,
            alignItems: 'stretch',
          }}
        >
          <Space vertical spacing={6} style={{ width: '100%' }}>
            <Button size='small' icon={<IconEdit />} style={{ width: '100%' }} onClick={() => navigate(`/console/product-score/${record.id}/info`)}>
              产品信息
            </Button>
            <Button size='small' style={{ width: '100%' }} onClick={() => openQuickAI(record)}>
              AI智能输入
            </Button>
          </Space>
          <Space vertical spacing={6} style={{ width: '100%' }}>
            <Button
              size='small'
              theme='solid'
              type='primary'
              icon={<IconBolt />}
              style={{ width: '100%' }}
              loading={scoringId === record.id}
              onClick={() => scoreProduct(record)}
            >
              AI评分
            </Button>
            <Button
              size='small'
              icon={<IconFile />}
              style={{ width: '100%' }}
              disabled={!isScored(record)}
              onClick={() => navigate(`/console/product-score/${record.id}/report`)}
            >
              报告
            </Button>
          </Space>
          <Button
            size='small'
            disabled={!isScored(record)}
            style={{ height: '100%' }}
            onClick={() => navigate(`/console/product-score/${record.id}/chat`)}
          >
            AI聊天
          </Button>
        </div>
      ),
    },
  ];

  return (
    <div style={{ paddingTop: 56, height: '100%', display: 'flex', flexDirection: 'column', gap: 16 }}>
      <Card>
        <div
          style={{
            display: 'flex',
            alignItems: 'flex-start',
            justifyContent: 'space-between',
            gap: 16,
            flexWrap: 'wrap',
          }}
        >
          <div>
            <Title heading={4} style={{ margin: 0 }}>
              产品评分
            </Title>
            <Text type='tertiary'>
              先整理产品信息，再用 New API 模型按 28 维五层链路评分。
            </Text>
          </div>
          <Space wrap>
            <Select
              placeholder='选择模型'
              style={{ width: 280 }}
              value={selectedModel}
              optionList={modelOptions}
              filter
              onChange={setSelectedModel}
            />
            <Button icon={<IconRefresh />} onClick={loadProducts}>
              刷新
            </Button>
            <Button
              theme='solid'
              type='primary'
              icon={<IconPlus />}
              onClick={() => setAddModalVisible(true)}
            >
              添加商品
            </Button>
          </Space>
        </div>
      </Card>

      <Card bodyStyle={{ padding: 0, height: '100%' }} style={{ flex: 1, minHeight: 0 }}>
        <Spin spinning={loading}>
          <Table
            rowKey='id'
            columns={columns}
            dataSource={products}
            pagination={false}
            empty={<Empty description='还没有产品' />}
            scroll={{ x: 1660, y: 'calc(100vh - 276px)' }}
          />
        </Spin>
      </Card>

      <Modal
        title='添加商品'
        visible={addModalVisible}
        onCancel={() => setAddModalVisible(false)}
        onOk={createProduct}
        confirmLoading={creating}
        okText='保存'
        cancelText='取消'
      >
        <Space vertical style={{ width: '100%' }}>
          <Input placeholder='产品名称' value={productForm.name} onChange={(value) => updateForm('name', value)} />
          <Input placeholder='产品链接' value={productForm.source_url} onChange={(value) => updateForm('source_url', value)} />
          <Input placeholder='图片链接' value={productForm.image_url} onChange={(value) => updateForm('image_url', value)} />
          <Space style={{ width: '100%' }}>
            <Input placeholder='平台' value={productForm.platform} onChange={(value) => updateForm('platform', value)} />
            <Input placeholder='类目' value={productForm.category} onChange={(value) => updateForm('category', value)} />
            <Input placeholder='目标市场' value={productForm.target_market} onChange={(value) => updateForm('target_market', value)} />
          </Space>
          <TextArea
            autosize={{ minRows: 3, maxRows: 6 }}
            placeholder='备注、供应链、竞品、价格、图片信息等'
            value={productForm.notes}
            onChange={(value) => updateForm('notes', value)}
          />
        </Space>
      </Modal>

      <Modal
        title={quickAIProduct ? `${quickAIProduct.name} - AI智能输入` : 'AI智能输入'}
        visible={Boolean(quickAIProduct)}
        onCancel={() => setQuickAIProduct(null)}
        onOk={completeInputWithAI}
        confirmLoading={quickAIWorking}
        okText='开始补全'
        cancelText='取消'
      >
        <TextArea
          autosize={{ minRows: 6, maxRows: 10 }}
          placeholder='粘贴你知道的产品信息、链接、价格、供应链、竞品、图片描述等，AI 会补全产品信息表。'
          value={quickAIInput}
          onChange={setQuickAIInput}
        />
      </Modal>
    </div>
  );
}

export default ProductScore;
