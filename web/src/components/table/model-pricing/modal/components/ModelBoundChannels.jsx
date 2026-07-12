import React from 'react';
import { Card, Avatar, Typography, Tag, Space, Empty } from '@douyinfe/semi-ui';
import { IconLink } from '@douyinfe/semi-icons';
import { stringToColor } from '../../../../../helpers';
import { CHANNEL_OPTIONS } from '../../../../../constants';

const { Text } = Typography;

/**
 * 获取渠道类型名称
 * @param {number} type 渠道类型 ID
 * @param {Function} t 翻译函数
 * @returns {string} 渠道类型名称
 */
const getChannelTypeName = (type, t) => {
  const channelOption = CHANNEL_OPTIONS.find((opt) => opt.value === type);
  return channelOption
    ? channelOption.label
    : t('未知渠道类型 {{type}}', { type });
};

/**
 * ModelBoundChannels 组件
 * 显示模型绑定的渠道列表（按类型去重）
 */
const ModelBoundChannels = ({ modelData, t }) => {
  const channels = modelData?.bound_channels || [];

  // 按渠道类型去重，只保留唯一的类型
  const uniqueChannelTypes = [...new Set(channels.map((c) => c.type))];

  return (
    <Card className='!rounded-2xl shadow-sm border-0 mb-6'>
      <div className='flex items-center mb-4'>
        <Avatar size='small' color='cyan' className='mr-2 shadow-md'>
          <IconLink size={16} />
        </Avatar>
        <div>
          <Text className='text-lg font-medium'>{t('已绑定渠道')}</Text>
          <div className='text-xs text-gray-600'>
            {t('当前支持该模型的渠道列表')}
          </div>
        </div>
      </div>
      <div>
        {uniqueChannelTypes.length === 0 ? (
          <Empty
            image={
              <IconLink
                size={48}
                style={{ color: 'var(--semi-color-text-2)' }}
              />
            }
            description={t('暂无绑定渠道')}
          />
        ) : (
          <Space wrap>
            {uniqueChannelTypes.map((type) => (
              <Tag
                key={`channel-type-${type}`}
                color={stringToColor(getChannelTypeName(type, t))}
                shape='circle'
                size='large'
              >
                {getChannelTypeName(type, t)}
              </Tag>
            ))}
          </Space>
        )}
      </div>
    </Card>
  );
};

export default ModelBoundChannels;
