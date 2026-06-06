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
  Input,
  Select,
  Space,
  Spin,
  Tag,
  TextArea,
  Typography,
} from '@douyinfe/semi-ui';
import { IconBolt, IconRefresh, IconSave } from '@douyinfe/semi-icons';
import { API, authHeader, showError, showSuccess } from '../../helpers';
import {
  boolOptions,
  computeMissingFields,
  getPathValue,
  getSourceStatus,
  inputGroups,
  normalizeBoolInput,
  normalizeListInput,
  parseBoolInput,
  parseListInput,
  setPathValue,
  sourceStatusOptions,
} from './utils';

const { Text, Title } = Typography;

const withAuth = (config = {}) => ({
  ...config,
  headers: {
    ...authHeader(),
    ...(config.headers || {}),
  },
});

function normalizeNumber(value) {
  if (value === '' || value === undefined || value === null) return null;
  const next = Number(value);
  return Number.isFinite(next) ? next : null;
}

function ProductScoreInfo() {
  const { id } = useParams();
  const navigate = useNavigate();
  const [product, setProduct] = useState(null);
  const [inputRecord, setInputRecord] = useState(null);
  const [data, setData] = useState({});
  const [sourceStatuses, setSourceStatuses] = useState({});
  const [models, setModels] = useState([]);
  const [selectedModel, setSelectedModel] = useState('');
  const [aiText, setAIText] = useState('');
  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);
  const [aiWorking, setAIWorking] = useState(false);

  const missingFields = useMemo(() => computeMissingFields(data), [data]);
  const modelOptions = useMemo(
    () => models.map((model) => ({ label: model, value: model })),
    [models],
  );

  const loadModels = async () => {
    const res = await API.get('/api/user/models', withAuth());
    const { success, data: modelData } = res.data || {};
    if (success) {
      const nextModels = Array.isArray(modelData) ? modelData : [];
      setModels(nextModels);
      if (!selectedModel && nextModels.length > 0) setSelectedModel(nextModels[0]);
    }
  };

  const loadAll = async () => {
    setLoading(true);
    try {
      const [productRes, inputRes] = await Promise.all([
        API.get(`/api/productscore/products/${id}`, withAuth()),
        API.get(`/api/productscore/products/${id}/input`, withAuth()),
      ]);
      if (!productRes.data?.success) {
        showError(productRes.data?.message || '获取产品失败');
        return;
      }
      if (!inputRes.data?.success) {
        showError(inputRes.data?.message || '获取产品信息失败');
        return;
      }
      setProduct(productRes.data.data);
      setInputRecord(inputRes.data.data);
      setData(inputRes.data.data?.data || {});
      setSourceStatuses(inputRes.data.data?.source_statuses || {});
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadModels();
    loadAll();
  }, [id]);

  const updateField = (field, value) => {
    let nextValue = value;
    if (field.type === 'number') nextValue = normalizeNumber(value);
    if (field.type === 'list') nextValue = parseListInput(value);
    if (field.type === 'boolean') nextValue = parseBoolInput(value);
    setData((prev) => setPathValue(prev, field.path, nextValue));
    setSourceStatuses((prev) => ({
      ...prev,
      [field.path]: prev[field.path] === 'AI推断' ? '待用户确认' : '用户提供',
    }));
  };

  const updateSourceStatus = (path, value) => {
    setSourceStatuses((prev) => ({ ...prev, [path]: value }));
  };

  const buildProductPatch = () => ({
    name: getPathValue(data, 'product.raw_name') || product?.name || '',
    description: getPathValue(data, 'product.definition') || product?.description || '',
    source_url: getPathValue(data, 'product.source_url') || product?.source_url || '',
    url: getPathValue(data, 'product.source_url') || product?.url || '',
    image_url: getPathValue(data, 'product.image_url') || product?.image_url || '',
    platform: getPathValue(data, 'product.target_platform') || product?.platform || '',
    category: getPathValue(data, 'product.category') || product?.category || '',
    target_market: getPathValue(data, 'product.target_country') || product?.target_market || '',
    price: getPathValue(data, 'pricing_cost.selling_price.value'),
    cost: getPathValue(data, 'pricing_cost.purchase_cost.value'),
  });

  const saveInput = async () => {
    setSaving(true);
    try {
      const status = missingFields.length === 0 ? 'ready' : 'draft';
      const [productRes, inputRes] = await Promise.all([
        API.put(
          `/api/productscore/products/${id}`,
          buildProductPatch(),
          withAuth(),
        ),
        API.put(
          `/api/productscore/products/${id}/input`,
          {
            data,
            source_statuses: sourceStatuses,
            missing_required_fields: missingFields,
            ai_draft_markdown: inputRecord?.ai_draft_markdown || '',
            status,
          },
          withAuth(),
        ),
      ]);
      if (!productRes.data?.success) {
        showError(productRes.data?.message || '保存产品失败');
        return;
      }
      if (!inputRes.data?.success) {
        showError(inputRes.data?.message || '保存产品信息失败');
        return;
      }
      showSuccess('产品信息已保存');
      await loadAll();
    } catch (error) {
      showError(error.message || '保存失败');
    } finally {
      setSaving(false);
    }
  };

  const completeWithAI = async () => {
    if (!selectedModel) {
      showError('请先选择模型');
      return;
    }
    setAIWorking(true);
    try {
      await saveInput();
      const res = await API.post(
        `/api/productscore/products/${id}/input/ai-complete`,
        {
          model: selectedModel,
          content: aiText,
        },
        withAuth(),
      );
      const { success, data: nextInput, message } = res.data || {};
      if (!success) {
        showError(message || 'AI智能补全失败');
        return;
      }
      setInputRecord(nextInput);
      setData(nextInput?.data || {});
      setSourceStatuses(nextInput?.source_statuses || {});
      showSuccess('AI已补全，请确认来源状态和关键字段');
    } catch (error) {
      showError(error.message || 'AI智能补全失败');
    } finally {
      setAIWorking(false);
    }
  };

  const renderField = (field) => {
    const value = getPathValue(data, field.path);
    const sourceStatus = getSourceStatus(sourceStatuses, field.path, value);
    const commonProps = {
      style: { width: '100%' },
    };
    let control;
    if (field.type === 'textarea') {
      control = (
        <TextArea
          {...commonProps}
          autosize={{ minRows: 2, maxRows: 5 }}
          value={value || ''}
          onChange={(next) => updateField(field, next)}
        />
      );
    } else if (field.type === 'list') {
      control = (
        <TextArea
          {...commonProps}
          autosize={{ minRows: 2, maxRows: 5 }}
          value={normalizeListInput(value)}
          onChange={(next) => updateField(field, next)}
        />
      );
    } else if (field.type === 'boolean') {
      control = (
        <Select
          {...commonProps}
          optionList={boolOptions}
          value={normalizeBoolInput(value)}
          onChange={(next) => updateField(field, next)}
        />
      );
    } else {
      control = (
        <Input
          {...commonProps}
          value={value ?? ''}
          onChange={(next) => updateField(field, next)}
        />
      );
    }

    return (
      <div key={field.path} style={{ display: 'grid', gridTemplateColumns: '160px minmax(0, 1fr) 150px', gap: 10, alignItems: 'center' }}>
        <Text>{field.label}</Text>
        {control}
        <Select
          optionList={sourceStatusOptions}
          value={sourceStatus}
          onChange={(next) => updateSourceStatus(field.path, next)}
        />
      </div>
    );
  };

  return (
    <div style={{ paddingTop: 56, display: 'flex', flexDirection: 'column', gap: 16 }}>
      <Card>
        <div style={{ display: 'flex', justifyContent: 'space-between', gap: 16, flexWrap: 'wrap' }}>
          <Space>
            <Button onClick={() => navigate('/console/product-score')}>返回</Button>
            <div>
              <Title heading={4} style={{ margin: 0 }}>
                {product?.name || '产品信息'}
              </Title>
              <Text type='tertiary'>补齐 Skill 需要的结构化输入项，AI评分会读取这里的数据。</Text>
            </div>
          </Space>
          <Space wrap>
            <Select placeholder='选择模型' style={{ width: 260 }} value={selectedModel} optionList={modelOptions} filter onChange={setSelectedModel} />
            <Button icon={<IconRefresh />} onClick={loadAll}>刷新</Button>
            <Button theme='solid' type='primary' icon={<IconSave />} loading={saving} onClick={saveInput}>保存</Button>
          </Space>
        </div>
      </Card>

      <Spin spinning={loading}>
        <Card>
          <Space vertical align='start' style={{ width: '100%' }}>
            <Space wrap>
              <Tag color={missingFields.length === 0 ? 'green' : 'orange'}>
                {missingFields.length === 0 ? '关键字段已齐' : `缺少 ${missingFields.length} 个关键字段`}
              </Tag>
              {(inputRecord?.missing_required_fields || missingFields).slice(0, 8).map((field) => (
                <Tag key={field}>{field}</Tag>
              ))}
            </Space>
            <TextArea
              autosize={{ minRows: 3, maxRows: 8 }}
              placeholder='把你知道的产品资料粘贴到这里：产品链接、1688信息、售价、采购价、重量、物流、竞品、达人内容方向等。'
              value={aiText}
              onChange={setAIText}
            />
            <Button icon={<IconBolt />} loading={aiWorking} onClick={completeWithAI}>
              AI智能补全
            </Button>
            {inputRecord?.ai_draft_markdown ? (
              <Text type='tertiary' style={{ whiteSpace: 'pre-wrap' }}>
                {inputRecord.ai_draft_markdown}
              </Text>
            ) : null}
          </Space>
        </Card>

        {inputGroups.map((group) => (
          <Card key={group.title} title={group.title}>
            <Space vertical align='start' spacing={12} style={{ width: '100%' }}>
              {group.fields.map(renderField)}
            </Space>
          </Card>
        ))}

        {!inputGroups.length ? <Empty description='暂无输入项' /> : null}
      </Spin>
    </div>
  );
}

export default ProductScoreInfo;
