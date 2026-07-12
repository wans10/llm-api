import React from 'react';
import { SideSheet, Typography, Button, Divider } from '@douyinfe/semi-ui';
import { IconClose } from '@douyinfe/semi-icons';

import { useIsMobile } from '../../../../hooks/common/useIsMobile';
import ModelHeader from './components/ModelHeader';
import ModelBasicInfo from './components/ModelBasicInfo';
import ModelEndpoints from './components/ModelEndpoints';
import ModelPricingTable from './components/ModelPricingTable';
import ModelBoundChannels from './components/ModelBoundChannels';
import DynamicPricingBreakdown from './components/DynamicPricingBreakdown';

const { Text } = Typography;

const ModelDetailSideSheet = ({
  visible,
  onClose,
  modelData,
  groupRatio,
  currency,
  siteDisplayType,
  tokenUnit,
  displayPrice,
  showRatio,
  usableGroup,
  vendorsMap,
  endpointMap,
  autoGroups,
  // 缓存比率阈值--LLM Hub
  cacheRatio,
  // 5分钟缓存创建比率阈值--LLM Hub
  cacheCreationRatio5m,
  // 1小时缓存创建比率阈值--LLM Hub
  cacheCreationRatio1h,
  // 图片比率阈值--LLM Hub
  imageRatio,
  // 音频比率阈值--LLM Hub
  audioRatio,
  // 音频补全比率阈值--LLM Hub
  audioCompletionRatio,
  t,
}) => {
  const isMobile = useIsMobile();

  return (
    <SideSheet
      placement='right'
      title={
        <ModelHeader modelData={modelData} vendorsMap={vendorsMap} t={t} />
      }
      bodyStyle={{
        padding: '0',
        display: 'flex',
        flexDirection: 'column',
        borderBottom: '1px solid var(--semi-color-border)',
      }}
      visible={visible}
      width={isMobile ? '100%' : 800}
      closeIcon={
        <Button
          className='semi-button-tertiary semi-button-size-small semi-button-borderless'
          type='button'
          icon={<IconClose />}
          onClick={onClose}
        />
      }
      onCancel={onClose}
    >
      <div style={{ paddingTop: 16, paddingBottom: 16 }}>
        {!modelData && (
          <div className='flex justify-center items-center py-10'>
            <Text type='secondary'>{t('加载中...')}</Text>
          </div>
        )}
        {modelData && (
          <>
            <div style={{ padding: '0 24px' }}>
              <ModelBasicInfo
                modelData={modelData}
                vendorsMap={vendorsMap}
                t={t}
              />
            </div>
            <Divider margin={16} />
            <div style={{ padding: '0 24px' }}>
              <ModelEndpoints
                modelData={modelData}
                endpointMap={endpointMap}
                t={t}
              />
            </div>
            <Divider margin={16} />
            <div style={{ padding: '0 24px' }}>
              <ModelBoundChannels modelData={modelData} t={t} />
            </div>
            {modelData.billing_mode === 'tiered_expr' &&
              modelData.billing_expr && (
                <>
                  <Divider margin={16} />
                  <div style={{ padding: '0 24px' }}>
                    <DynamicPricingBreakdown
                      billingExpr={modelData.billing_expr}
                      t={t}
                    />
                  </div>
                </>
              )}
            <Divider margin={16} />
            <div style={{ padding: '0 24px' }}>
              <ModelPricingTable
                modelData={modelData}
                groupRatio={groupRatio}
                currency={currency}
                siteDisplayType={siteDisplayType}
                tokenUnit={tokenUnit}
                displayPrice={displayPrice}
                showRatio={showRatio}
                usableGroup={usableGroup}
                autoGroups={autoGroups}
                // 缓存命中率指标--LLM Hub
                cacheRatio={cacheRatio}
                // 5分钟缓存创建比率指标--LLM Hub
                cacheCreationRatio5m={cacheCreationRatio5m}
                // 1小时缓存创建比率指标--LLM Hub
                cacheCreationRatio1h={cacheCreationRatio1h}
                // 图片缓存比率指标--LLM Hub
                imageRatio={imageRatio}
                // 音频比率指标--LLM Hub
                audioRatio={audioRatio}
                // 音频补全比率指标--LLM Hub
                audioCompletionRatio={audioCompletionRatio}
                t={t}
              />
            </div>
            <Divider margin={16} />
          </>
        )}
      </div>
    </SideSheet>
  );
};

export default ModelDetailSideSheet;
