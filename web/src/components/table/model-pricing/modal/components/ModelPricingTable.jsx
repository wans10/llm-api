import React from 'react';
import { Avatar, Typography, Table, Tag } from '@douyinfe/semi-ui';
import { IconCoinMoneyStroked } from '@douyinfe/semi-icons';
// formatSegmentRuleDescription: 用于格式化段规则描述的函数--LLM Hub
import {
  calculateModelPrice,
  formatSegmentRuleDescription,
  getModelPriceItems,
} from '../../../../../helpers';

const { Text } = Typography;

const ModelPricingTable = ({
  modelData,
  groupRatio,
  currency,
  siteDisplayType,
  tokenUnit,
  displayPrice,
  showRatio,
  usableGroup,
  autoGroups = [],
  // 缓存比率配置对象--LLM Hub
  cacheRatio = {},
  // 5分钟创建比率缓存对象--LLM Hub
  cacheCreationRatio5m = {},
  // 1小时创建比率缓存对象--LLM Hub
  cacheCreationRatio1h = {},
  // 图像比率配置对象--LLM Hub
  imageRatio = {},
  // 音频比率配置对象--LLM Hub
  audioRatio = {},
  // 音频补全比率配置对象--LLM Hub
  audioCompletionRatio = {},
  t,
}) => {
  const modelEnableGroups = Array.isArray(modelData?.enable_groups)
    ? modelData.enable_groups
    : [];
  const autoChain = autoGroups.filter((g) => modelEnableGroups.includes(g));

  // 检查模型数据中的模型名称是否包含'claude'字符串--LLM Hub
  // 行39-280
  const isClaudeModel =
    modelData?.model_name?.toLowerCase().includes('claude') || false;

  // 检查当前模型是否配置了图片比例值--LLM Hub
  const hasImageRatio = (imageRatio[modelData?.model_name] || 0) > 0;
  // 检查当前模型是否配置了音频比例值--LLM Hub
  const hasAudioRatio = (audioRatio[modelData?.model_name] || 0) > 0;
  // 检查当前模型是否配置了音频补全比例值--LLM Hub
  const hasAudioCompletionRatio =
    (audioCompletionRatio[modelData?.model_name] || 0) > 0;

  // 渲染分段定价表--LLM Hub
  const renderSegmentedPricingTable = (group) => {
    const priceData = calculateModelPrice({
      record: modelData,
      selectedGroup: group,
      groupRatio,
      tokenUnit,
      displayPrice,
      currency,
    });

    if (!priceData.useSegmentedPricing || !priceData.segmentedPrices) {
      return null;
    }

    const tableData = priceData.segmentedPrices.map((segment, index) => {
      // Calculate cache prices
      const modelCacheRatio = cacheRatio[modelData?.model_name] || 0;
      const modelCacheCreationRatio5m =
        cacheCreationRatio5m[modelData?.model_name] || 0;
      const modelCacheCreationRatio1h =
        cacheCreationRatio1h[modelData?.model_name] || 0;
      const modelImageRatio = imageRatio[modelData?.model_name] || 0;
      // 获取模型音频比率，如果模型数据中不存在则默认为0--LLM Hub
      const modelAudioRatio = audioRatio[modelData?.model_name] || 0;
      // 获取模型音频完成比率，如果模型数据中不存在则默认为0--LLM Hub
      const modelAudioCompletionRatio =
        audioCompletionRatio[modelData?.model_name] || 0;
      const inputPriceNum = parseFloat(
        segment.inputPrice.replace(/[^0-9.]/g, ''),
      );
      const safeInputPriceNum = isNaN(inputPriceNum) ? 0 : inputPriceNum;
      const symbol = segment.inputPrice.replace(/[0-9.]/g, '');

      const cacheReadPrice =
        modelCacheRatio > 0
          ? `${symbol}${(safeInputPriceNum * modelCacheRatio).toFixed(4)}`
          : '-';
      const cacheWrite5mPrice =
        modelCacheCreationRatio5m > 0
          ? `${symbol}${(safeInputPriceNum * modelCacheCreationRatio5m).toFixed(4)}`
          : '-';
      const cacheWrite1hPrice =
        modelCacheCreationRatio1h > 0
          ? `${symbol}${(safeInputPriceNum * modelCacheCreationRatio1h).toFixed(4)}`
          : '-';
      const imageInputPrice =
        modelImageRatio > 0
          ? `${symbol}${(safeInputPriceNum * modelImageRatio).toFixed(4)}`
          : '-';
      const audioInputPrice =
        modelAudioRatio > 0
          ? `${symbol}${(safeInputPriceNum * modelAudioRatio).toFixed(4)}`
          : '-';
      const audioCompletionPrice =
        modelAudioCompletionRatio > 0 && modelAudioRatio > 0
          ? `${symbol}${(safeInputPriceNum * modelAudioRatio * modelAudioCompletionRatio).toFixed(4)}`
          : '-';

      return {
        key: index,
        rule: formatSegmentRuleDescription(segment.rule, t),
        inputPrice: segment.inputPrice,
        outputPrice: segment.completionPrice,
        cacheReadPrice: cacheReadPrice,
        cacheWrite5mPrice: cacheWrite5mPrice,
        cacheWrite1hPrice: cacheWrite1hPrice,
        imageInputPrice: imageInputPrice,
        audioInputPrice: audioInputPrice,
        audioCompletionPrice: audioCompletionPrice,
        priority: segment.rule.priority,
      };
    });

    const columns = [
      {
        title: t('规则条件'),
        dataIndex: 'rule',
        render: (text) => (
          <Text className='text-sm'>{text || t('默认规则')}</Text>
        ),
      },
      /*{
        title: t('优先级'),
        dataIndex: 'priority',
        width: 80,
        render: (text) => (
          <Tag color='white' size='small'>{text}</Tag>
        ),
      },*/
      {
        title: t('提示'),
        dataIndex: 'inputPrice',
        render: (text) => (
          <>
            <div className='font-semibold text-orange-600'>{text}</div>
            <div className='text-xs text-gray-500'>
              / {tokenUnit === 'K' ? '1K' : '1M'} tokens
            </div>
          </>
        ),
      },
      {
        title: t('补全'),
        dataIndex: 'outputPrice',
        render: (text) => (
          <>
            <div className='font-semibold text-orange-600'>{text}</div>
            <div className='text-xs text-gray-500'>
              / {tokenUnit === 'K' ? '1K' : '1M'} tokens
            </div>
          </>
        ),
      },
      {
        title: t('缓存读取'),
        dataIndex: 'cacheReadPrice',
        render: (text) => (
          <>
            <div className='font-semibold text-blue-600'>{text}</div>
            <div className='text-xs text-gray-500'>
              / {tokenUnit === 'K' ? '1K' : '1M'} tokens
            </div>
          </>
        ),
      },
    ];

    // Only add cache write columns for Claude models
    if (isClaudeModel) {
      columns.push(
        {
          title: t('5m缓存写入'),
          dataIndex: 'cacheWrite5mPrice',
          render: (text) => (
            <>
              <div className='font-semibold text-purple-600'>{text}</div>
              <div className='text-xs text-gray-500'>
                / {tokenUnit === 'K' ? '1K' : '1M'} tokens
              </div>
            </>
          ),
        },
        {
          title: t('1h缓存写入'),
          dataIndex: 'cacheWrite1hPrice',
          render: (text) => (
            <>
              <div className='font-semibold text-indigo-600'>{text}</div>
              <div className='text-xs text-gray-500'>
                / {tokenUnit === 'K' ? '1K' : '1M'} tokens
              </div>
            </>
          ),
        },
      );
    }

    // Only add image input column if model has image ratio configured
    if (hasImageRatio) {
      columns.push({
        title: t('图片输入'),
        dataIndex: 'imageInputPrice',
        render: (text) => (
          <>
            <div className='font-semibold text-green-600'>{text}</div>
            <div className='text-xs text-gray-500'>
              / {tokenUnit === 'K' ? '1K' : '1M'} tokens
            </div>
          </>
        ),
      });
    }

    // Only add audio input column if model has audio ratio configured
    if (hasAudioRatio) {
      columns.push({
        title: t('音频输入'),
        dataIndex: 'audioInputPrice',
        render: (text) => (
          <>
            <div className='font-semibold text-cyan-600'>{text}</div>
            <div className='text-xs text-gray-500'>
              / {tokenUnit === 'K' ? '1K' : '1M'} tokens
            </div>
          </>
        ),
      });
    }

    // Only add audio completion column if model has audio completion ratio configured
    if (hasAudioCompletionRatio) {
      columns.push({
        title: t('音频补全'),
        dataIndex: 'audioCompletionPrice',
        render: (text) => (
          <>
            <div className='font-semibold text-cyan-600'>{text}</div>
            <div className='text-xs text-gray-500'>
              / {tokenUnit === 'K' ? '1K' : '1M'} tokens
            </div>
          </>
        ),
      });
    }

    return (
      <div className='mb-4'>
        <div className='mb-2'>
          <Tag color='violet' size='small' shape='circle'>
            {group}
            {t('分组')}
          </Tag>
          <Text className='text-sm text-gray-600 ml-2'>
            {t('分段定价规则')}（{t('倍率')}: {groupRatio[group] || 1}x）
          </Text>
        </div>
        <Table
          dataSource={tableData}
          columns={columns}
          pagination={false}
          size='small'
          bordered={false}
          className='!rounded-lg'
        />
      </div>
    );
  };

  const renderGroupPriceTable = () => {
    // 仅展示模型可用的分组：模型 enable_groups 与用户可用分组的交集

    const availableGroups = Object.keys(usableGroup || {})
      .filter((g) => g !== '')
      .filter((g) => g !== 'auto')
      .filter((g) => modelEnableGroups.includes(g));

    // 准备表格数据
    const tableData = availableGroups.map((group) => {
      const priceData = modelData
        ? calculateModelPrice({
            record: modelData,
            selectedGroup: group,
            groupRatio,
            tokenUnit,
            displayPrice,
            currency,
            quotaDisplayType: siteDisplayType,
          })
        : { inputPrice: '-', outputPrice: '-', price: '-' };

      // 获取分组倍率
      const groupRatioValue =
        groupRatio && groupRatio[group] ? groupRatio[group] : 1;

      // 从缓存比率对象中获取当前模型的各类缓存比率，如果不存在则默认为0--LLM Hub
      // 306-350
      const modelCacheRatio = cacheRatio[modelData?.model_name] || 0;
      const modelCacheCreationRatio5m =
        cacheCreationRatio5m[modelData?.model_name] || 0;
      const modelCacheCreationRatio1h =
        cacheCreationRatio1h[modelData?.model_name] || 0;
      const modelImageRatio = imageRatio[modelData?.model_name] || 0;
      const modelAudioRatio = audioRatio[modelData?.model_name] || 0;
      const modelAudioCompletionRatio =
        audioCompletionRatio[modelData?.model_name] || 0;

      let cacheReadPrice = '-';
      let cacheWrite5mPrice = '-';
      let cacheWrite1hPrice = '-';
      let imageInputPrice = '-';
      let audioInputPrice = '-';
      let audioCompletionPrice = '-';

      if (modelData?.quota_type === 0 && priceData.inputPrice && typeof priceData.inputPrice === 'string') {
        const inputPriceNum = parseFloat(
          priceData.inputPrice.replace(/[^0-9.]/g, ''),
        );
        const safeInputPriceNum = isNaN(inputPriceNum) ? 0 : inputPriceNum;
        const symbol = priceData.inputPrice.replace(/[0-9.]/g, '');

        if (modelCacheRatio > 0) {
          cacheReadPrice = `${symbol}${(safeInputPriceNum * modelCacheRatio).toFixed(4)}`;
        }
        if (modelCacheCreationRatio5m > 0) {
          cacheWrite5mPrice = `${symbol}${(safeInputPriceNum * modelCacheCreationRatio5m).toFixed(4)}`;
        }
        if (modelCacheCreationRatio1h > 0) {
          cacheWrite1hPrice = `${symbol}${(safeInputPriceNum * modelCacheCreationRatio1h).toFixed(4)}`;
        }
        if (modelImageRatio > 0) {
          imageInputPrice = `${symbol}${(safeInputPriceNum * modelImageRatio).toFixed(4)}`;
        }
        if (modelAudioRatio > 0) {
          audioInputPrice = `${symbol}${(safeInputPriceNum * modelAudioRatio).toFixed(4)}`;
        }
        if (modelAudioCompletionRatio > 0 && modelAudioRatio > 0) {
          audioCompletionPrice = `${symbol}${(safeInputPriceNum * modelAudioRatio * modelAudioCompletionRatio).toFixed(4)}`;
        }
      }

      return {
        key: group,
        group: group,
        ratio: groupRatioValue,
        billingType:
          modelData?.billing_mode === 'tiered_expr'
            ? t('动态计费')
            : modelData?.quota_type === 0
              ? t('按量计费')
              : modelData?.quota_type === 1
                ? t('按次计费')
                : '-',
        inputPrice: (modelData?.quota_type === 0 && modelData?.billing_mode !== 'tiered_expr') ? priceData.inputPrice : '-',
        outputPrice:
          (modelData?.quota_type === 0 && modelData?.billing_mode !== 'tiered_expr')
            ? priceData.completionPrice || priceData.outputPrice
            : '-',
        // 从缓存中读取价格信息--LLM Hub
        cacheReadPrice: cacheReadPrice,
        // 将价格信息写入5分钟缓存--LLM Hub
        cacheWrite5mPrice: cacheWrite5mPrice,
        // 将价格信息写入1小时缓存--LLM Hub
        cacheWrite1hPrice: cacheWrite1hPrice,
        // 处理图像输入并提取价格信息--LLM Hub
        imageInputPrice: imageInputPrice,
        // 音频输入价格
        audioInputPrice: audioInputPrice,
        // 音频补全价格
        audioCompletionPrice: audioCompletionPrice,
        fixedPrice: modelData?.quota_type === 1 ? priceData.price : '-',
        resolutionPrices: modelData?.quota_type === 1 ? priceData.resolutionPrices : [],
        isVideoModel: modelData?.quota_type === 1 ? priceData.isVideoModel : false,
      };
    });

    // 删除原定义表格列--LLM Hub
    const columns = [];

    const isDynamic = modelData?.billing_mode === 'tiered_expr';

    // 动态计费时始终显示倍率列，否则根据设置
    if (showRatio || isDynamic) {
      columns.push({
        title: t('分组倍率'),
        dataIndex: 'ratio',
        render: (text) => (
          <Tag color='blue' size='small' shape='circle'>
            {text}x
          </Tag>
        ),
      });
    }

    // 添加计费类型列
    /*columns.push({
      title: t('计费类型'),
      dataIndex: 'billingType',
      render: (text) => {
        let color = 'white';
        if (text === t('按量计费')) color = 'violet';
        else if (text === t('按次计费')) color = 'teal';
        else if (text === t('动态计费')) color = 'amber';
        return (
          <Tag color={color} size='small' shape='circle'>
            {text || '-'}
          </Tag>
        );
      },
    });*/

    if (modelData?.quota_type === 0 && modelData?.billing_mode !== 'tiered_expr') {
      // 按量计费
      columns.push(
        {
          title: siteDisplayType === 'TOKENS' ? t('计费摘要') : t('价格摘要'),
          dataIndex: 'inputPrice',
          render: (text) => (
            <>
              <div className='font-semibold text-orange-600'>{text}</div>
              <div className='text-xs text-gray-500'>
                / {tokenUnit === 'K' ? '1K' : '1M'} tokens
              </div>
            </>
          ),
        },
        {
          title: t('补全'),
          dataIndex: 'outputPrice',
          render: (text) => (
            <>
              <div className='font-semibold text-orange-600'>{text}</div>
              <div className='text-xs text-gray-500'>
                / {tokenUnit === 'K' ? '1K' : '1M'} tokens
              </div>
            </>
          ),
        },
        // 渲染缓存读取价格列--LLM Hub
        {
          title: t('缓存读取'),
          dataIndex: 'cacheReadPrice',
          render: (text) => (
            <>
              <div className='font-semibold text-blue-600'>{text}</div>
              <div className='text-xs text-gray-500'>
                / {tokenUnit === 'K' ? '1K' : '1M'} tokens
              </div>
            </>
          ),
        },
      );

      // 如果是Claude模型，则添加缓存写入价格列配置--LLM Hub
      if (isClaudeModel) {
        columns.push(
          {
            title: t('5m缓存写入'),
            dataIndex: 'cacheWrite5mPrice',
            render: (text) => (
              <>
                <div className='font-semibold text-purple-600'>{text}</div>
                <div className='text-xs text-gray-500'>
                  / {tokenUnit === 'K' ? '1K' : '1M'} tokens
                </div>
              </>
            ),
          },
          {
            title: t('1h缓存写入'),
            dataIndex: 'cacheWrite1hPrice',
            render: (text) => (
              <>
                <div className='font-semibold text-indigo-600'>{text}</div>
                <div className='text-xs text-gray-500'>
                  / {tokenUnit === 'K' ? '1K' : '1M'} tokens
                </div>
              </>
            ),
          },
        );
      }

      // 条件判断：检查是否需要显示图片比例相关列--LLM Hub
      if (hasImageRatio) {
        columns.push({
          title: t('图片输入'),
          dataIndex: 'imageInputPrice',
          render: (text) => (
            <>
              <div className='font-semibold text-green-600'>{text}</div>
              <div className='text-xs text-gray-500'>
                / {tokenUnit === 'K' ? '1K' : '1M'} tokens
              </div>
            </>
          ),
        });
      }

      // 条件判断：检查是否需要显示音频比例相关列--LLM Hub
      if (hasAudioRatio) {
        columns.push({
          title: t('音频输入'),
          dataIndex: 'audioInputPrice',
          render: (text) => (
            <>
              <div className='font-semibold text-cyan-600'>{text}</div>
              <div className='text-xs text-gray-500'>
                / {tokenUnit === 'K' ? '1K' : '1M'} tokens
              </div>
            </>
          ),
        });
      }

      // 条件判断：检查是否需要显示音频补全比例相关列--LLM Hub
      if (hasAudioCompletionRatio) {
        columns.push({
          title: t('音频补全'),
          dataIndex: 'audioCompletionPrice',
          render: (text) => (
            <>
              <div className='font-semibold text-cyan-600'>{text}</div>
              <div className='text-xs text-gray-500'>
                / {tokenUnit === 'K' ? '1K' : '1M'} tokens
              </div>
            </>
          ),
        });
      }
    } else if (modelData?.billing_mode === 'tiered_expr') {
      // 动态计费
      columns.push({
        title: siteDisplayType === 'TOKENS' ? t('计费摘要') : t('价格摘要'),
        dataIndex: 'billingType',
        render: () => (
          <Text type='tertiary' size='small'>
            {t('见上方动态计费详情')}
          </Text>
        ),
      });
    } else {
      // 按次/按秒计费
      columns.push({
        title: t('价格'),
        dataIndex: 'fixedPrice',
        render: (text, record) => {
          if (record.resolutionPrices && record.resolutionPrices.length > 0) {
            return (
              <div className='flex flex-col gap-1'>
                {record.resolutionPrices.map((rp, idx) => (
                  <div key={idx} className='flex items-center gap-1'>
                    <div className='font-semibold text-orange-600'>{rp.resolution}:</div>
                    <div className='font-semibold text-orange-600'>{rp.price}</div>
                    <div className='text-xs text-gray-500'>/ {t(rp.unit)}</div>
                  </div>
                ))}
              </div>
            );
          }
          return (
            <>
              <div className='font-semibold text-orange-600'>{text}</div>
              <div className='text-xs text-gray-500'>/ {record.isVideoModel ? t('秒') : t('次')}</div>
            </>
          );
        },
      });
    }

    return (
      <Table
        dataSource={tableData}
        columns={columns}
        pagination={false}
        size='small'
        bordered={false}
        className='!rounded-lg'
      />
    );
  };

  return (
    <div>
      <div className='flex items-center mb-4'>
        <Avatar size='small' color='orange' className='mr-2 shadow-md'>
          <IconCoinMoneyStroked size={16} />
        </Avatar>
        <div>
          <Text className='text-lg font-medium'>{t('分组价格')}</Text>
          <div className='text-xs text-gray-600'>
            {t('不同用户分组的价格信息')}
          </div>
        </div>
      </div>
      {autoChain.length > 0 && (
        <div className='flex flex-wrap items-center gap-1 mb-4'>
          <span className='text-sm text-gray-600'>{t('auto分组调用链路')}</span>
          <span className='text-sm'>→</span>
          {autoChain.map((g, idx) => (
            <React.Fragment key={g}>
              <Tag color='white' size='small' shape='circle'>
                {g}
                {t('分组')}
              </Tag>
              {idx < autoChain.length - 1 && <span className='text-sm'>→</span>}
            </React.Fragment>
          ))}
        </div>
      )}
      {/* 检查是否使用分段定价--LLM Hub */}
      {modelData?.use_segmented_pricing ? (
        // 显示分段定价表--LLM Hub
        <>
          {Object.keys(usableGroup || {})
            .filter((g) => g !== '' && g !== 'auto')
            .filter((g) => modelEnableGroups.includes(g))
            .map((group) => renderSegmentedPricingTable(group))}
        </>
      ) : (
        // 显示普通价格表
        renderGroupPriceTable()
      )}
    </div>
  );
};

export default ModelPricingTable;
