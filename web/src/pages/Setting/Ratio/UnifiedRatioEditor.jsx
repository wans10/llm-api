import React, { useEffect, useState, useRef } from 'react';
import {
    Table,
    Button,
    Input,
    Modal,
    Form,
    Space,
    Tag,
    Tooltip,
    Card,
    Typography,
    Banner,
    Popconfirm,
    Divider,
    RadioGroup,
    Radio,
} from '@douyinfe/semi-ui';
import {
    IconDelete,
    IconPlus,
    IconSearch,
    IconEdit,
    IconInfoCircle,
} from '@douyinfe/semi-icons';
import { API, showError, showSuccess } from '../../../helpers';
import { useTranslation } from 'react-i18next';

const { Text } = Typography;

export default function UnifiedRatioEditor({ refresh }) {
    const { t } = useTranslation();
    const [configs, setConfigs] = useState([]);
    const [loading, setLoading] = useState(false);
    const [visible, setVisible] = useState(false);
    const [editingConfig, setEditingConfig] = useState(null);
    const [searchText, setSearchText] = useState('');
    const [pricingSubMode, setPricingSubMode] = useState('ratio'); // 'ratio' or 'price-usd' or 'price-cny'
    const [tempPriceValues, setTempPriceValues] = useState({ input_price_usd: '', output_price_usd: '', input_price_cny: '', output_price_cny: '' }); // 临时存储价格值
    const formRef = useRef(null);

    // 汇率常量（从后端 model_ratio.go）
    const USD_TO_CNY_RATE = 7.3; // 1 USD = 7.3 RMB

    // 获取固定倍率的初始值（根据当前设置方式）
    const getFixedRatioInitValues = () => {
        if (!editingConfig) return {};

        const values = {
            model_name: editingConfig.model_name || '',
            enabled: editingConfig.enabled !== false,
            fixed_price: editingConfig.fixed_price,
            model_ratio: editingConfig.model_ratio,
            completion_ratio: editingConfig.completion_ratio,
        };

        // 根据设置方式计算额外的价格字段
        if (pricingSubMode === 'price-usd' && editingConfig.model_ratio !== undefined) {
            values.input_price_usd = parseFloat(calculateUsdPriceFromRatio(editingConfig.model_ratio).toFixed(6));
            if (editingConfig.completion_ratio !== undefined) {
                values.output_price_usd = parseFloat((values.input_price_usd * editingConfig.completion_ratio).toFixed(6));
            }
        } else if (pricingSubMode === 'price-cny' && editingConfig.model_ratio !== undefined) {
            values.input_price_cny = parseFloat(calculateCnyPriceFromRatio(editingConfig.model_ratio).toFixed(6));
            if (editingConfig.completion_ratio !== undefined) {
                values.output_price_cny = parseFloat((values.input_price_cny * editingConfig.completion_ratio).toFixed(6));
            }
        }

        return values;
    };

    // Load fixed ratio configurations
    const loadConfigs = async () => {
        setLoading(true);
        try {
            const optionsRes = await API.get('/api/option/');
            let fixedConfigs = [];

            if (optionsRes.data.success) {
                let modelPrice = {};
                let modelRatio = {};
                let completionRatio = {};

                optionsRes.data.data.forEach((item) => {
                    try {
                        if (item.key === 'ModelPrice') {
                            modelPrice = JSON.parse(item.value || '{}');
                        } else if (item.key === 'ModelRatio') {
                            modelRatio = JSON.parse(item.value || '{}');
                        } else if (item.key === 'CompletionRatio') {
                            completionRatio = JSON.parse(item.value || '{}');
                        }
                    } catch (e) {
                        console.error(t('解析配置失败') + ':', e);
                    }
                });

                const allModelNames = new Set([
                    ...Object.keys(modelPrice),
                    ...Object.keys(modelRatio),
                ]);

                allModelNames.forEach((modelName) => {
                    const config = {
                        model_name: modelName,
                        enabled: true,
                        rules: [],
                        is_fixed_mode: true,
                    };
                    if (modelPrice[modelName] !== undefined) config.fixed_price = modelPrice[modelName];
                    if (modelRatio[modelName] !== undefined) config.model_ratio = modelRatio[modelName];
                    if (completionRatio[modelName] !== undefined) config.completion_ratio = completionRatio[modelName];
                    fixedConfigs.push(config);
                });
            }

            setConfigs(fixedConfigs);
        } catch (error) {
            showError(t('加载倍率配置失败') + ': ' + error.message);
        } finally {
            setLoading(false);
        }
    };

    useEffect(() => {
        void loadConfigs();
    }, []);

    // 价格转换辅助函数
    // 根据后端定义：1 === $0.002 / 1K tokens
    // 即：1倍率 = $0.002/1K = $2.0/1M tokens
    // 所以：价格($/1M tokens) = 倍率 × 2
    //      倍率 = 价格($/1M tokens) ÷ 2
    const calculateRatioFromUsdPrice = (pricePerMillion) => {
        return pricePerMillion / 2.0;
    };

    const calculateUsdPriceFromRatio = (ratio) => {
        return ratio * 2.0;
    };

    const calculateRatioFromCnyPrice = (pricePerMillion) => {
        // 先转换为美元，再计算倍率
        const priceUsd = pricePerMillion / USD_TO_CNY_RATE;
        return priceUsd / 2.0;
    };

    const calculateCnyPriceFromRatio = (ratio) => {
        // 先计算美元价格，再转换为人民币
        const priceUsd = ratio * 2.0;
        return priceUsd * USD_TO_CNY_RATE;
    };

    const calculateCompletionRatioFromPrices = (inputPrice, outputPrice) => {
        if (!inputPrice || inputPrice === 0) {
            showError(t('输入价格不能为0'));
            return '';
        }
        return outputPrice / inputPrice;
    };

    // 处理输入价格变化（美元）
    const handleInputPriceUsdChange = (value) => {
        setTempPriceValues(prev => ({ ...prev, input_price_usd: value }));
        if (!isNaN(value) && value !== '') {
            const pricePerMillion = parseFloat(value);
            const ratio = calculateRatioFromUsdPrice(pricePerMillion);
            formRef.current?.formApi?.setValue('model_ratio', ratio);
        }
    };

    // 处理输出价格变化（美元）
    const handleOutputPriceUsdChange = (value) => {
        setTempPriceValues(prev => ({ ...prev, output_price_usd: value }));
        if (!isNaN(value) && value !== '' && tempPriceValues.input_price_usd) {
            const outputPrice = parseFloat(value);
            const inputPrice = parseFloat(tempPriceValues.input_price_usd);
            if (inputPrice > 0) {
                const completionRatio = calculateCompletionRatioFromPrices(inputPrice, outputPrice);
                formRef.current?.formApi?.setValue('completion_ratio', completionRatio);
            }
        }
    };

    // 处理输入价格变化（人民币）
    const handleInputPriceCnyChange = (value) => {
        setTempPriceValues(prev => ({ ...prev, input_price_cny: value }));
        if (!isNaN(value) && value !== '') {
            const priceCny = parseFloat(value);
            const ratio = calculateRatioFromCnyPrice(priceCny);
            formRef.current?.formApi?.setValue('model_ratio', ratio);
            // 同步更新美元价格
            const priceUsd = calculateUsdPriceFromRatio(ratio);
            setTempPriceValues(prev => ({ ...prev, input_price_usd: priceUsd.toFixed(4) }));
        }
    };

    // 处理输出价格变化（人民币）
    const handleOutputPriceCnyChange = (value) => {
        setTempPriceValues(prev => ({ ...prev, output_price_cny: value }));
        if (!isNaN(value) && value !== '' && tempPriceValues.input_price_cny) {
            const outputPriceCny = parseFloat(value);
            const inputPriceCny = parseFloat(tempPriceValues.input_price_cny);
            const outputPriceUsd = outputPriceCny / USD_TO_CNY_RATE;
            const inputPriceUsd = inputPriceCny / USD_TO_CNY_RATE;
            if (inputPriceUsd > 0) {
                const completionRatio = calculateCompletionRatioFromPrices(inputPriceUsd, outputPriceUsd);
                formRef.current?.formApi?.setValue('completion_ratio', completionRatio);
                setTempPriceValues(prev => ({ ...prev, output_price_usd: outputPriceUsd.toFixed(4) }));
            }
        }
    };

    const handleAdd = () => {
        setEditingConfig(null);
        setPricingSubMode('ratio');
        setTempPriceValues({ input_price_usd: '', output_price_usd: '', input_price_cny: '', output_price_cny: '' });
        setVisible(true);
    };

    const handleModalClose = () => {
        setVisible(false);
        setEditingConfig(null);
        setPricingSubMode('ratio');
        setTempPriceValues({ input_price_usd: '', output_price_usd: '', input_price_cny: '', output_price_cny: '' });
        // 重置表单
        formRef.current?.formApi?.reset();
    };

    const handleEdit = (config) => {
        // 创建完整的编辑配置对象，确保所有字段都被保留
        const fullConfig = {
            ...config,
            model_name: config.model_name,
            enabled: config.enabled !== false,
            fixed_price: config.fixed_price,
            model_ratio: config.model_ratio,
            completion_ratio: config.completion_ratio,
            rules: [],
        };


        // 如果有倍率值，计算对应的价格值用于显示
        const initialPriceValues = { input_price_usd: '', output_price_usd: '', input_price_cny: '', output_price_cny: '' };
        if (config.model_ratio !== undefined && config.model_ratio !== '') {
            const inputPriceUsd = calculateUsdPriceFromRatio(parseFloat(config.model_ratio));
            const inputPriceCny = calculateCnyPriceFromRatio(parseFloat(config.model_ratio));
            initialPriceValues.input_price_usd = inputPriceUsd.toFixed(4);
            initialPriceValues.input_price_cny = inputPriceCny.toFixed(4);

            if (config.completion_ratio !== undefined && config.completion_ratio !== '') {
                const outputPriceUsd = inputPriceUsd * parseFloat(config.completion_ratio);
                const outputPriceCny = inputPriceCny * parseFloat(config.completion_ratio);
                initialPriceValues.output_price_usd = outputPriceUsd.toFixed(4);
                initialPriceValues.output_price_cny = outputPriceCny.toFixed(4);
            }
        }

        // 设置所有状态
        setEditingConfig(fullConfig);
        setPricingSubMode('ratio');
        setTempPriceValues(initialPriceValues);

        // 打开 Modal，并在下一个渲染周期后填充表单
        setVisible(true);
    };

    const handleDelete = async (modelName) => {
        try {
            // 删除固定倍率：从系统选项中删除
            const optionsRes = await API.get('/api/option/');
            if (!optionsRes.data.success) {
                showError(t('获取当前配置失败'));
                return;
            }

            let modelPrice = {};
            let modelRatio = {};
            let completionRatio = {};

            optionsRes.data.data.forEach((item) => {
                try {
                    if (item.key === 'ModelPrice') {
                        modelPrice = JSON.parse(item.value || '{}');
                    } else if (item.key === 'ModelRatio') {
                        modelRatio = JSON.parse(item.value || '{}');
                    } else if (item.key === 'CompletionRatio') {
                        completionRatio = JSON.parse(item.value || '{}');
                    }
                } catch (e) {
                    console.error('解析配置失败:', e);
                }
            });

            // 删除该模型的配置
            delete modelPrice[modelName];
            delete modelRatio[modelName];
            delete completionRatio[modelName];

            // 保存配置
            const requestQueue = [
                API.put('/api/option/', {
                    key: 'ModelPrice',
                    value: JSON.stringify(modelPrice, null, 2),
                }),
                API.put('/api/option/', {
                    key: 'ModelRatio',
                    value: JSON.stringify(modelRatio, null, 2),
                }),
                API.put('/api/option/', {
                    key: 'CompletionRatio',
                    value: JSON.stringify(completionRatio, null, 2),
                }),
            ];

            const results = await Promise.all(requestQueue);
            const allSuccess = results.every((r) => r.data.success);

            if (allSuccess) {
                showSuccess(t('删除成功'));
                loadConfigs();
                // 通知父组件刷新以同步其他标签页的数据
                if (refresh) {
                    refresh();
                }
            } else {
                showError(t('删除失败，请重试'));
            }
        } catch (error) {
            showError(t('删除失败') + ': ' + error.message);
        }
    };



    const handleSubmit = async () => {
        const values = formRef.current?.formApi?.getValues();

        if (!values?.model_name) {
            showError(t('请输入模型名称'));
            return;
        }

        try {
            // 固定倍率模式：更新系统选项（ModelPrice、ModelRatio、CompletionRatio）
            if (values.fixed_price === undefined && values.model_ratio === undefined) {
                showError(t('请至少设置固定价格或模型倍率'));
                return;
            }

            const modelName = values.model_name;

            // 获取当前的配置
            const modelPriceRes = await API.get('/api/option/');
            if (!modelPriceRes.data.success) {
                showError(t('获取当前配置失败'));
                return;
            }

            // 解析现有配置
            let modelPrice = {};
            let modelRatio = {};
            let completionRatio = {};

            modelPriceRes.data.data.forEach((item) => {
                try {
                    if (item.key === 'ModelPrice') {
                        modelPrice = JSON.parse(item.value || '{}');
                    } else if (item.key === 'ModelRatio') {
                        modelRatio = JSON.parse(item.value || '{}');
                    } else if (item.key === 'CompletionRatio') {
                        completionRatio = JSON.parse(item.value || '{}');
                    }
                } catch (e) {
                    console.error(t('解析配置失败') + ':', e);
                }
            });

            // 更新配置
            if (values.fixed_price !== undefined) {
                // 设置固定价格，清除倍率
                modelPrice[modelName] = parseFloat(values.fixed_price);
                delete modelRatio[modelName];
                delete completionRatio[modelName];
            } else {
                // 设置倍率，清除固定价格
                delete modelPrice[modelName];
                if (values.model_ratio !== undefined) {
                    modelRatio[modelName] = parseFloat(values.model_ratio);
                }
                if (values.completion_ratio !== undefined) {
                    completionRatio[modelName] = parseFloat(values.completion_ratio);
                }
            }

            // 保存配置
            const requestQueue = [];

            requestQueue.push(
                API.put('/api/option/', {
                    key: 'ModelPrice',
                    value: JSON.stringify(modelPrice, null, 2),
                })
            );
            requestQueue.push(
                API.put('/api/option/', {
                    key: 'ModelRatio',
                    value: JSON.stringify(modelRatio, null, 2),
                })
            );
            requestQueue.push(
                API.put('/api/option/', {
                    key: 'CompletionRatio',
                    value: JSON.stringify(completionRatio, null, 2),
                })
            );

            const results = await Promise.all(requestQueue);
            const allSuccess = results.every((r) => r.data.success);

            if (allSuccess) {
                showSuccess(editingConfig ? t('更新成功') : t('创建成功'));
                setVisible(false);
                loadConfigs();
                // 通知父组件刷新以同步其他标签页的数据
                if (refresh) {
                    refresh();
                }
            } else {
                showError(t('保存失败，请重试'));
            }
        } catch (error) {
            showError(t('保存失败') + ': ' + error.message);
        }
    };

    const formatTokenRange = (min, max) => {
        const formatNum = (num) => {
            if (num === 0) return t('无限制');
            if (num >= 1000) return `${(num / 1000).toFixed(0)}K`;
            return num;
        };

        if (min === 0 && max === 0) return t('无限制');
        if (min === 0) return `≤ ${formatNum(max)}`;
        if (max === 0) return `> ${formatNum(min)}`;
        return `${formatNum(min)} ~ ${formatNum(max)}`;
    };

    // 判断配置是否为固定倍率模式
    const checkIsFixedMode = (config) => {
        // 如果明确标记了 is_fixed_mode，直接使用该标记
        if (config.is_fixed_mode === true) return true;
        if (config.is_fixed_mode === false) return false;

        // 如果没有规则或规则为空数组，认为固定倍率
        if (!config.rules || config.rules.length === 0) return true;

        // 如果有多条规则，肯定是分段倍率
        if (config.rules.length > 1) return false;

        // 如果只有一条规则，检查是否所有token范围都为0（代表固定倍率的特殊表示）
        if (config.rules.length === 1) {
            const rule = config.rules[0];
            return rule.input_min === 0 && rule.input_max === 0 &&
                rule.output_min === 0 && rule.output_max === 0;
        }

        return false;
    };

    const columns = [
        {
            title: t('模型名称'),
            dataIndex: 'model_name',
            key: 'model_name',
            render: (text) => <Text strong>{text}</Text>,
        },
        {
            title: t('状态'),
            dataIndex: 'enabled',
            key: 'enabled',
            render: (enabled) => (
                <Tag color={enabled ? 'green' : 'red'}>
                    {enabled ? t('启用') : t('禁用')}
                </Tag>
            ),
        },
        {
            title: t('配置详情'),
            dataIndex: 'rules',
            key: 'config_detail',
            render: (rules, record) => {
                const isFixed = checkIsFixedMode(record);
                if (isFixed) {
                    // 固定倍率模式
                    if (record.fixed_price !== undefined) {
                        return <Text>{t('固定价格')}: ${record.fixed_price}</Text>;
                    }
                    if (record.model_ratio !== undefined || record.completion_ratio !== undefined) {
                        return (
                            <Text>
                                {t('模型倍率')}: {record.model_ratio || '-'} | {t('补全倍率')}: {record.completion_ratio || '-'}
                            </Text>
                        );
                    }
                    return '-';
                }

                // 分段倍率模式
                if (!rules || rules.length === 0) return '-';
                return (
                    <Space>
                        {rules.slice(0, 2).map((rule, idx) => (
                            <Tooltip
                                key={idx}
                                content={`${t('输入')}: ${formatTokenRange(rule.input_min, rule.input_max)} | ${t('输出')}: ${formatTokenRange(rule.output_min, rule.output_max)} | ${t('模型倍率')}: ${rule.model_ratio} | ${t('补全倍率')}: ${rule.completion_ratio}`}
                            >
                                <Tag>{t('规则')} {idx + 1}</Tag>
                            </Tooltip>
                        ))}
                        {rules.length > 2 && <Text type="tertiary">{t('等')} {rules.length} {t('条')}</Text>}
                    </Space>
                );
            },
        },
        {
            title: t('操作'),
            key: 'action',
            render: (_, record) => (
                <Space>
                    <Button
                        icon={<IconEdit />}
                        theme="borderless"
                        size="small"
                        onClick={() => handleEdit(record)}
                    >
                        {t('编辑')}
                    </Button>
                    <Popconfirm
                        title={t('确认删除此配置？')}
                        content={t('删除后该模型将使用默认倍率计费')}
                        onConfirm={() => handleDelete(record.model_name)}
                    >
                        <Button
                            icon={<IconDelete />}
                            theme="borderless"
                            size="small"
                            type="danger"
                        >
                            {t('删除')}
                        </Button>
                    </Popconfirm>
                </Space>
            ),
        },
    ];

    const filteredConfigs = configs.filter((config) =>
        config.model_name.toLowerCase().includes(searchText.toLowerCase())
    );

    return (
        <div style={{ padding: '20px' }}>
            <Banner
                type="info"
                icon={<IconInfoCircle />}
                description={t('统一倍率管理说明')}
                style={{ marginBottom: 20 }}
            />

            <Space style={{ marginBottom: 16 }}>
                <Input
                    prefix={<IconSearch />}
                    placeholder={t('搜索模型名称')}
                    value={searchText}
                    onChange={(value) => setSearchText(value)}
                    style={{ width: 300 }}
                />
                <Button
                    icon={<IconPlus />}
                    theme="solid"
                    onClick={handleAdd}
                >
                    {t('新增配置')}
                </Button>
            </Space>

            <Table
                columns={columns}
                dataSource={filteredConfigs}
                loading={loading}
                pagination={{
                    pageSize: 10,
                    showSizeChanger: true,
                }}
                rowKey="model_name"
            />

            <Modal
                title={editingConfig ? t('编辑倍率配置') : t('新增倍率配置')}
                visible={visible}
                onCancel={handleModalClose}
                onOk={handleSubmit}
                width={1100}
                style={{ maxHeight: '80vh' }}
            >
                <Form
                    key={editingConfig ? `edit-${editingConfig.model_name}` : 'add-new'}
                    ref={formRef}
                    labelPosition="left"
                    labelWidth={120}
                >
                    <Form.Input
                        field="model_name"
                        label={t('模型名称')}
                        placeholder={t('例如：gpt-4, doubao-seed-1.6')}
                        rules={[{ required: true, message: t('请输入模型名称') }]}
                        disabled={!!editingConfig}
                        initValue={editingConfig?.model_name || ''}
                    />
                    <Form.Switch
                        field="enabled"
                        label={t('启用状态')}
                        checkedText={t('启用')}
                        uncheckedText={t('禁用')}
                        initValue={editingConfig?.enabled !== false}
                    />

                    <Divider margin="20px" />

                    {/* 固定倍率模式 */}
                    <Card
                        style={{
                            marginBottom: 16,
                            backgroundColor: '#f8f9fa',
                        }}
                        bodyStyle={{ padding: 20 }}
                    >
                        <Space vertical align="start" style={{ width: '100%' }}>
                            <Text strong>{t('固定倍率设置')}</Text>
                            <Text type="tertiary" size="small">
                                {t('固定价格优先级提示')}
                            </Text>

                            <Form.InputNumber
                                field="fixed_price"
                                label={t('固定价格')}
                                placeholder={t('固定价格说明')}
                                min={0}
                                step={0.01}
                                style={{ width: '100%' }}
                                prefix="$"
                                initValue={editingConfig?.fixed_price}
                                rules={[{ type: 'number', min: 0, message: t('固定价格不能小于0') }]}
                            />

                            <Divider margin="12px">{t('或按量计费')}</Divider>

                            {/* 价格设置方式选择 */}
                            <div style={{ width: '100%' }}>
                                <Space align="start" style={{ marginBottom: 12 }}>
                                    <Text strong style={{ lineHeight: '32px' }}>{t('设置方式')}：</Text>
                                    <RadioGroup
                                        type="button"
                                        value={pricingSubMode}
                                        onChange={(e) => setPricingSubMode(e.target.value)}
                                        buttonSize="small"
                                    >
                                        <Radio value="ratio">{t('按倍率')}</Radio>
                                        <Radio value="price-usd">{t('按美元价格')}</Radio>
                                        <Radio value="price-cny">{t('按人民币价格')}</Radio>
                                    </RadioGroup>
                                </Space>
                            </div>

                            {/* 按倍率设置 */}
                            {pricingSubMode === 'ratio' && (
                                <Space style={{ width: '100%' }}>
                                    <Form.InputNumber
                                        field="model_ratio"
                                        label={t('模型倍率')}
                                        placeholder={t('输入token倍率')}
                                        min={0}
                                        step={0.1}
                                        style={{ width: 200 }}
                                        initValue={editingConfig?.model_ratio}
                                    />
                                    <Form.InputNumber
                                        field="completion_ratio"
                                        label={t('补全倍率')}
                                        placeholder={t('输出token倍率')}
                                        min={0}
                                        step={0.1}
                                        style={{ width: 200 }}
                                        initValue={editingConfig?.completion_ratio}
                                    />
                                </Space>
                            )}

                            {/* 按美元价格设置 */}
                            {pricingSubMode === 'price-usd' && (
                                <>
                                    <Space style={{ width: '100%' }}>
                                        <Form.InputNumber
                                            field="input_price_usd"
                                            label={t('输入价格')}
                                            placeholder={t('输入token价格')}
                                            min={0}
                                            step={0.01}
                                            style={{ width: 200 }}
                                            suffix="$/1M tokens"
                                            initValue={getFixedRatioInitValues().input_price_usd}
                                            onChange={handleInputPriceUsdChange}
                                        />
                                        <Form.InputNumber
                                            field="output_price_usd"
                                            label={t('输出价格')}
                                            placeholder={t('输出token价格')}
                                            min={0}
                                            step={0.01}
                                            style={{ width: 200 }}
                                            suffix="$/1M tokens"
                                            initValue={getFixedRatioInitValues().output_price_usd}
                                            onChange={handleOutputPriceUsdChange}
                                        />
                                    </Space>
                                    <Text type="tertiary" size="small">
                                        {t('当前倍率')}：{t('输入')} {formRef.current?.formApi?.getValue('model_ratio')?.toFixed(2) || '0.00'}x，
                                        {t('输出')} {formRef.current?.formApi?.getValue('completion_ratio')?.toFixed(2) || '0.00'}x
                                    </Text>
                                </>
                            )}

                            {/* 按人民币价格设置 */}
                            {pricingSubMode === 'price-cny' && (
                                <>
                                    <Space style={{ width: '100%' }}>
                                        <Form.InputNumber
                                            field="input_price_cny"
                                            label={t('输入价格')}
                                            placeholder={t('输入token价格')}
                                            min={0}
                                            step={0.01}
                                            style={{ width: 200 }}
                                            suffix="¥/1M tokens"
                                            initValue={getFixedRatioInitValues().input_price_cny}
                                            onChange={handleInputPriceCnyChange}
                                        />
                                        <Form.InputNumber
                                            field="output_price_cny"
                                            label={t('输出价格')}
                                            placeholder={t('输出token价格')}
                                            min={0}
                                            step={0.01}
                                            style={{ width: 200 }}
                                            suffix="¥/1M tokens"
                                            initValue={getFixedRatioInitValues().output_price_cny}
                                            onChange={handleOutputPriceCnyChange}
                                        />
                                    </Space>
                                    <Text type="tertiary" size="small">
                                        {t('当前倍率')}：{t('输入')} {formRef.current?.formApi?.getValue('model_ratio')?.toFixed(2) || '0.00'}x，
                                        {t('输出')} {formRef.current?.formApi?.getValue('completion_ratio')?.toFixed(2) || '0.00'}x
                                        （{t('汇率')}：1 USD = {USD_TO_CNY_RATE} CNY）
                                    </Text>
                                </>
                            )}

                            <Banner
                                type="warning"
                                description={t('固定价格提示')}
                                style={{ marginTop: 12 }}
                            />
                        </Space>
                    </Card>
                </Form>
            </Modal>
        </div>
    );
}
