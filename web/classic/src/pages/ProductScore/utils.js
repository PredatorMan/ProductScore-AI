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

export const sourceStatusOptions = [
  { label: '用户提供', value: '用户提供' },
  { label: 'AI推断', value: 'AI推断' },
  { label: '待用户确认', value: '待用户确认' },
  { label: '待补充', value: '待补充' },
  { label: '不适用', value: '不适用' },
];

export const boolOptions = [
  { label: '待补充', value: '' },
  { label: '是', value: 'true' },
  { label: '否', value: 'false' },
  { label: '不适用', value: 'na' },
];

export const requiredInputPaths = [
  'product.definition',
  'product.target_platform',
  'product.target_country',
  'pricing_cost.selling_price.value',
  'pricing_cost.purchase_cost.value',
  'pricing_cost.first_leg_shipping.value',
  'pricing_cost.last_mile_shipping.value',
  'pricing_cost.platform_commission_rate.value',
  'pricing_cost.acos.value',
  'supply_chain.moq',
  'supply_chain.production_days',
  'logistics_compliance.required_certifications',
  'ip_patent.trademark_patent_checked',
  'user_business_assumption.first_batch_budget',
  'user_business_assumption.expected_payback_days',
];

export const inputGroups = [
  {
    title: '基础信息',
    fields: [
      { path: 'product.raw_name', label: '原始产品名称' },
      { path: 'product.standard_name_cn', label: '标准化产品名称' },
      { path: 'product.standard_name_en', label: '英文名建议' },
      { path: 'product.category', label: '产品类目' },
      { path: 'product.definition', label: '一句话定义', type: 'textarea' },
      { path: 'product.target_platform', label: '目标平台' },
      { path: 'product.target_country', label: '销售国家' },
      { path: 'product.target_users', label: '目标用户', type: 'list' },
      { path: 'product.source_url', label: '产品链接' },
      { path: 'product.image_url', label: '图片链接' },
    ],
  },
  {
    title: '价格与成本',
    fields: [
      { path: 'pricing_cost.selling_price.value', label: '预估售价', type: 'number' },
      { path: 'pricing_cost.purchase_cost.value', label: '采购价', type: 'number' },
      { path: 'pricing_cost.weight_kg.value', label: '单件重量 kg', type: 'number' },
      { path: 'pricing_cost.package_size_cm.length', label: '包装长 cm', type: 'number' },
      { path: 'pricing_cost.package_size_cm.width', label: '包装宽 cm', type: 'number' },
      { path: 'pricing_cost.package_size_cm.height', label: '包装高 cm', type: 'number' },
      { path: 'pricing_cost.first_leg_shipping.value', label: '头程运费', type: 'number' },
      { path: 'pricing_cost.last_mile_shipping.value', label: '尾程配送费', type: 'number' },
      { path: 'pricing_cost.platform_commission_rate.value', label: '平台佣金率', type: 'number' },
      { path: 'pricing_cost.payment_fee_rate.value', label: '支付手续费率', type: 'number' },
      { path: 'pricing_cost.acos.value', label: '广告 ACOS', type: 'number' },
      { path: 'pricing_cost.return_rate.value', label: '退货率', type: 'number' },
      { path: 'pricing_cost.other_cost.value', label: '其他成本', type: 'number' },
    ],
  },
  {
    title: '供应链',
    fields: [
      { path: 'supply_chain.supplier_count', label: '供应商数量', type: 'number' },
      { path: 'supply_chain.moq', label: 'MOQ', type: 'number' },
      { path: 'supply_chain.sample_days', label: '打样周期 天', type: 'number' },
      { path: 'supply_chain.production_days', label: '备货周期 天', type: 'number' },
      { path: 'supply_chain.in_stock', label: '是否现货', type: 'boolean' },
      { path: 'supply_chain.customizable', label: '是否可定制', type: 'boolean' },
      { path: 'supply_chain.backup_supplier', label: '是否有备用供应商', type: 'boolean' },
    ],
  },
  {
    title: '物流与合规',
    fields: [
      { path: 'logistics_compliance.has_battery', label: '是否含电池', type: 'boolean' },
      { path: 'logistics_compliance.has_liquid', label: '是否含液体', type: 'boolean' },
      { path: 'logistics_compliance.has_powder', label: '是否含粉末', type: 'boolean' },
      { path: 'logistics_compliance.has_magnet', label: '是否含磁性', type: 'boolean' },
      { path: 'logistics_compliance.food_contact', label: '是否食品接触', type: 'boolean' },
      { path: 'logistics_compliance.children_related', label: '是否儿童相关', type: 'boolean' },
      { path: 'logistics_compliance.electronics', label: '是否电子元件', type: 'boolean' },
      { path: 'logistics_compliance.required_certifications', label: '目标市场认证', type: 'list' },
      { path: 'logistics_compliance.supplier_can_provide_certifications', label: '供应商能否提供认证', type: 'boolean' },
      { path: 'logistics_compliance.platform_restriction_checked', label: '是否查过平台禁售', type: 'boolean' },
      { path: 'logistics_compliance.special_logistics_requirement', label: '特殊物流要求', type: 'textarea' },
    ],
  },
  {
    title: 'IP 与专利',
    fields: [
      { path: 'ip_patent.has_brand_or_ip_element', label: '是否有品牌/IP元素', type: 'boolean' },
      { path: 'ip_patent.similar_to_known_brand', label: '是否像知名品牌或爆款', type: 'boolean' },
      { path: 'ip_patent.trademark_patent_checked', label: '是否做过商标/专利检索', type: 'boolean' },
      { path: 'ip_patent.authorization_available', label: '供应商授权文件', type: 'boolean' },
      { path: 'ip_patent.design_or_print_risk', label: '外观/图案/印字风险', type: 'textarea' },
    ],
  },
  {
    title: '市场与竞品',
    fields: [
      { path: 'market_competition.tiktok_video_count', label: 'TikTok同类视频数量', type: 'number' },
      { path: 'market_competition.tiktok_viral_views', label: 'TikTok爆款播放量', type: 'number' },
      { path: 'market_competition.amazon_monthly_sales_estimate', label: 'Amazon同类月销估算', type: 'number' },
      { path: 'market_competition.competitor_price_range', label: '竞品价格区间' },
      { path: 'market_competition.competitor_review_count', label: '竞品评价数', type: 'number' },
      { path: 'market_competition.top_brand_count', label: '头部品牌数量', type: 'number' },
      { path: 'market_competition.google_trends', label: 'Google Trends趋势' },
      { path: 'market_competition.substitutes', label: '主要替代品', type: 'list' },
    ],
  },
  {
    title: '内容与达人',
    fields: [
      { path: 'content_influencer.video_angles', label: '可拍摄内容方向', type: 'list' },
      { path: 'content_influencer.first_3_second_hooks', label: '前3秒钩子', type: 'list' },
      { path: 'content_influencer.has_visual_change', label: '是否有变化', type: 'boolean' },
      { path: 'content_influencer.has_before_after', label: '是否有对比', type: 'boolean' },
      { path: 'content_influencer.has_demo', label: '是否好演示', type: 'boolean' },
      { path: 'content_influencer.has_asmr_or_satisfying', label: '是否有解压/满足感', type: 'boolean' },
      { path: 'content_influencer.has_novelty', label: '是否有新奇点', type: 'boolean' },
      { path: 'content_influencer.suitable_influencers', label: '适合达人类型', type: 'list' },
      { path: 'content_influencer.influencer_cost_estimate', label: '达人合作成本估算' },
    ],
  },
  {
    title: '用户初步判断',
    fields: [
      { path: 'user_business_assumption.reason_to_choose', label: '为什么想做这个品', type: 'textarea' },
      { path: 'user_business_assumption.main_concern', label: '最担心什么', type: 'textarea' },
      { path: 'user_business_assumption.first_batch_budget', label: '预计首批投入', type: 'number' },
      { path: 'user_business_assumption.expected_payback_days', label: '希望多久回本 天', type: 'number' },
    ],
  },
];

export function unwrapPageItems(payload) {
  if (Array.isArray(payload)) return payload;
  return payload?.items || payload?.data || payload?.records || [];
}

export function formatScore(value) {
  if (value === undefined || value === null || Number(value) === 0) return '-';
  return Number(value).toFixed(1);
}

export function getPathValue(data, path) {
  return path.split('.').reduce((current, key) => {
    if (current === undefined || current === null) return undefined;
    return current[key];
  }, data);
}

export function setPathValue(data, path, value) {
  const next = { ...(data || {}) };
  const parts = path.split('.');
  let current = next;
  parts.forEach((part, index) => {
    if (index === parts.length - 1) {
      current[part] = value;
      return;
    }
    current[part] = { ...(current[part] || {}) };
    current = current[part];
  });
  return next;
}

export function normalizeListInput(value) {
  if (Array.isArray(value)) return value.join('\n');
  return value || '';
}

export function parseListInput(value) {
  return String(value || '')
    .split(/\n|,|，/)
    .map((item) => item.trim())
    .filter(Boolean);
}

export function normalizeBoolInput(value) {
  if (value === true) return 'true';
  if (value === false) return 'false';
  if (value === '不适用') return 'na';
  return value || '';
}

export function parseBoolInput(value) {
  if (value === 'true') return true;
  if (value === 'false') return false;
  if (value === 'na') return '不适用';
  return null;
}

export function isMissingValue(value) {
  if (value === undefined || value === null) return true;
  if (typeof value === 'string') return value.trim() === '';
  if (Array.isArray(value)) return value.length === 0;
  return false;
}

export function computeMissingFields(data) {
  return requiredInputPaths.filter((path) => isMissingValue(getPathValue(data, path)));
}

export function getSourceStatus(sourceStatuses, path, value) {
  return sourceStatuses?.[path] || (isMissingValue(value) ? '待补充' : '用户提供');
}

export function getLayerScore(record, key) {
  const value = record?.[key];
  if (value === undefined || value === null || Number(value) === 0) return '-';
  return Number(value).toFixed(0);
}
