import React, { useEffect, useState, useRef } from 'react';
import { Button, Form, Spin, Typography, Banner } from '@douyinfe/semi-ui';
import { API, showError, showSuccess, showWarning } from '../../../helpers';
import { useTranslation } from 'react-i18next';

/**
 * 模型排序配置设置组件--LLM Hub
 *
 * 用于在后台管理界面编辑模型在价格页面的显示顺序。
 * 配置存储在后端 Option 表的 ModelSortOrder 字段，
 * 格式为 JSON 数组字符串。
 */
export default function SettingsModelSort(props) {
  const { t } = useTranslation();
  const [loading, setLoading] = useState(false);
  const [inputs, setInputs] = useState({
    ModelSortOrder: '',
  });
  const refForm = useRef();
  const [inputsRow, setInputsRow] = useState(inputs);

  // 示例配置
  const exampleConfig = `["gpt-5.2", "claude-opus-4.5", "gemini-3-pro", "deepseek-v3.2", "qwen3-max"]`;

  function handleFieldChange(fieldName) {
    return (value) => {
      setInputs((inputs) => ({ ...inputs, [fieldName]: value }));
    };
  }

  // 移除 JSON 中的注释（支持 // 和 /* */ 风格）--LLM Hub
  function stripJSONComments(str) {
    if (!str) return str;
    // 移除单行注释 // ...
    let result = str.replace(/\/\/[^\n]*/g, '');
    // 移除多行注释 /* ... */
    result = result.replace(/\/\*[\s\S]*?\*\//g, '');
    // 移除尾随逗号（在 ] 或 } 之前的逗号）
    result = result.replace(/,\s*([}\]])/g, '$1');
    return result;
  }

  // 验证 JSON 格式（支持带注释的 JSONC 格式）--LLM Hub
  function validateJSON(value) {
    if (!value || value.trim() === '') {
      return true; // 空值允许
    }
    try {
      // 先移除注释再解析
      const cleanJSON = stripJSONComments(value);
      const parsed = JSON.parse(cleanJSON);
      if (!Array.isArray(parsed)) {
        return t('必须是 JSON 数组格式');
      }
      if (!parsed.every((item) => typeof item === 'string')) {
        return t('数组中的每个元素必须是字符串');
      }
      return true;
    } catch (e) {
      return t('JSON 格式无效');
    }
  }

  function onSubmit() {
    const value = inputs.ModelSortOrder;

    // 验证 JSON 格式
    const validationResult = validateJSON(value);
    if (validationResult !== true) {
      showError(validationResult);
      return;
    }

    // 移除注释后生成纯 JSON 保存到后端--LLM Hub
    const cleanJSON = stripJSONComments(value);
    let saveValue = '';
    if (cleanJSON && cleanJSON.trim()) {
      try {
        const parsed = JSON.parse(cleanJSON);
        saveValue = JSON.stringify(parsed);
      } catch (e) {
        console.error('Invalid JSON:', e, 'Input:', cleanJSON);
        showError(t('JSON 格式无效，配置未保存'));
        return; // Exit early, don't save invalid config
      }
    }

    // 检查是否有修改（比较处理后的值）
    const currentClean = stripJSONComments(inputsRow.ModelSortOrder || '');
    let currentSaveValue = '';
    if (currentClean && currentClean.trim()) {
      try {
        currentSaveValue = JSON.stringify(JSON.parse(currentClean));
      } catch (e) {
        currentSaveValue = '';
      }
    }
    if (saveValue === currentSaveValue) {
      showWarning(t('你似乎并没有修改什么'));
      return;
    }

    setLoading(true);
    API.put('/api/option/', {
      key: 'ModelSortOrder',
      value: saveValue,
    })
      .then((res) => {
        if (res.data.success) {
          showSuccess(t('保存成功'));
          setInputsRow({ ModelSortOrder: saveValue });
          // 更新输入框为处理后的纯 JSON
          setInputs({ ModelSortOrder: saveValue });
          if (props.refresh) {
            props.refresh();
          }
        } else {
          showError(res.data.message || t('保存失败'));
        }
      })
      .catch(() => {
        showError(t('保存失败，请重试'));
      })
      .finally(() => {
        setLoading(false);
      });
  }

  // 格式化 JSON（美化显示，同时移除注释）--LLM Hub
  function formatJSON() {
    const value = inputs.ModelSortOrder;
    if (!value || value.trim() === '') {
      return;
    }
    try {
      const cleanJSON = stripJSONComments(value);
      const parsed = JSON.parse(cleanJSON);
      const formatted = JSON.stringify(parsed, null, 2);
      setInputs({ ...inputs, ModelSortOrder: formatted });
    } catch (e) {
      showError(t('JSON 格式无效，无法格式化'));
    }
  }

  // 压缩 JSON（单行显示，同时移除注释）--LLM Hub
  function compressJSON() {
    const value = inputs.ModelSortOrder;
    if (!value || value.trim() === '') {
      return;
    }
    try {
      const cleanJSON = stripJSONComments(value);
      const parsed = JSON.parse(cleanJSON);
      const compressed = JSON.stringify(parsed);
      setInputs({ ...inputs, ModelSortOrder: compressed });
    } catch (e) {
      showError(t('JSON 格式无效，无法压缩'));
    }
  }

  useEffect(() => {
    const currentInputs = {};
    for (let key in props.options) {
      if (Object.keys(inputs).includes(key)) {
        currentInputs[key] = props.options[key] || '';
      }
    }
    setInputs(currentInputs);
    setInputsRow(structuredClone(currentInputs));
    if (refForm.current) {
      refForm.current.setValues(currentInputs);
    }
  }, [props.options]);

  return (
    <>
      <Spin spinning={loading}>
        <Form
          values={inputs}
          getFormApi={(formAPI) => (refForm.current = formAPI)}
          style={{ marginBottom: 15 }}
        >
          <Form.Section text={t('价格页面模型排序')}>
            <Banner
              type='info'
              description={t(
                '配置模型在价格页面的显示顺序。留空则使用默认排序。格式为 JSON 数组，支持 // 注释。保存时注释会被自动移除。',
              )}
              style={{ marginBottom: 16 }}
            />
            <Form.TextArea
              field={'ModelSortOrder'}
              label={t('模型排序配置')}
              placeholder={t('例如：') + exampleConfig}
              onChange={handleFieldChange('ModelSortOrder')}
              autosize={{ minRows: 4, maxRows: 12 }}
              showClear
              rules={[{ validator: (rule, value) => validateJSON(value) }]}
            />
            <Typography.Text type='tertiary' size='small'>
              {t(
                '提示：数组中的模型名称将按顺序优先显示，不在数组中的模型按默认规则排序。',
              )}
            </Typography.Text>
            <div style={{ marginTop: 12, display: 'flex', gap: 8 }}>
              <Button size='default' onClick={onSubmit}>
                {t('保存模型排序')}
              </Button>
              <Button size='default' type='tertiary' onClick={formatJSON}>
                {t('格式化')}
              </Button>
              <Button size='default' type='tertiary' onClick={compressJSON}>
                {t('压缩')}
              </Button>
            </div>
          </Form.Section>
        </Form>
      </Spin>
    </>
  );
}
