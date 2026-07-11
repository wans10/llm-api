import React, { useState } from 'react';
import { Link } from 'react-router-dom';
import { Button, Dropdown } from '@douyinfe/semi-ui';
import { Menu, ChevronRight, Languages } from 'lucide-react';
import { CN, TW, GB, FR, RU, JP, VN } from 'country-flag-icons/react/3x2';
import SkeletonWrapper from '../components/SkeletonWrapper';

const Navigation = ({
  mainNavLinks,
  isMobile,
  isLoading,
  userState,
  pricingRequireAuth,
  currentLang,
  onLanguageChange,
  t,
}) => {
  const [dropdownVisible, setDropdownVisible] = useState(false);

  // 语言列表--LLM Hub
  const languages = [
    { code: 'zh-CN', name: '简体中文', Flag: CN },
    { code: 'zh-TW', name: '繁體中文', Flag: TW },
    { code: 'en', name: 'English', Flag: GB },
    { code: 'fr', name: 'Français', Flag: FR },
    { code: 'ja', name: '日本語', Flag: JP },
    { code: 'ru', name: 'Русский', Flag: RU },
    { code: 'vi', name: 'Tiếng Việt', Flag: VN },
  ];

  // 获取链接目标路径--LLM Hub
  const getTargetPath = (link) => {
    if (link.itemKey === 'console' && !userState.user) {
      return '/login';
    }
    if (link.itemKey === 'pricing' && pricingRequireAuth && !userState.user) {
      return '/login';
    }
    return link.to;
  };

  // 渲染桌面端导航链接--LLM Hub
  const renderDesktopNavLinks = () => {
    const baseClasses =
      'flex-shrink-0 flex items-center gap-1 font-semibold rounded-md transition-all duration-200 ease-in-out';
    const hoverClasses = 'hover:text-semi-color-primary';
    const spacingClasses = 'p-2';

    const commonLinkClasses = `${baseClasses} ${spacingClasses} ${hoverClasses}`;

    return mainNavLinks.map((link) => {
      const linkContent = <span>{link.text}</span>;

      if (link.isExternal) {
        return (
          <a
            key={link.itemKey}
            href={link.externalLink}
            target='_blank'
            rel='noopener noreferrer'
            className={commonLinkClasses}
          >
            {linkContent}
          </a>
        );
      }

      return (
        <Link key={link.itemKey} to={getTargetPath(link)} className={commonLinkClasses}>
          {linkContent}
        </Link>
      );
    });
  };

  // 处理语言切换--LLM Hub
  const handleLanguageSelect = (langCode) => {
    if (onLanguageChange) {
      onLanguageChange(langCode);
    }
    setDropdownVisible(false);
  };

  // 渲染移动端下拉菜单--LLM Hub
  const renderMobileDropdown = () => {
    return (
      <Dropdown
        visible={dropdownVisible}
        onVisibleChange={setDropdownVisible}
        position='bottomLeft'
        render={
          <Dropdown.Menu className='!bg-semi-color-bg-overlay !border-semi-color-border !shadow-lg !rounded-xl dark:!bg-gray-700 dark:!border-gray-600 !min-w-[160px] !py-1'>
              {/* 导航链接--LLM Hub */}
              {mainNavLinks.map((link) => {
                if (link.isExternal) {
                  return (
                    <Dropdown.Item
                      key={link.itemKey}
                      className='!px-4 !py-2.5 !text-sm !text-semi-color-text-0 hover:!bg-semi-color-fill-1 dark:!text-gray-200 dark:hover:!bg-blue-500 dark:hover:!text-white !rounded-lg !mx-1'
                    >
                      <a
                        href={link.externalLink}
                        target='_blank'
                        rel='noopener noreferrer'
                        className='flex items-center w-full'
                        onClick={() => setDropdownVisible(false)}
                      >
                        <span className='font-medium'>{link.text}</span>
                      </a>
                    </Dropdown.Item>
                  );
                }

                return (
                  <Dropdown.Item
                    key={link.itemKey}
                    className='!px-4 !py-2.5 !text-sm !text-semi-color-text-0 hover:!bg-semi-color-fill-1 dark:!text-gray-200 dark:hover:!bg-blue-500 dark:hover:!text-white !rounded-lg !mx-1'
                  >
                    <Link
                      to={getTargetPath(link)}
                      className='flex items-center w-full'
                      onClick={() => setDropdownVisible(false)}
                    >
                      <span className='font-medium'>{link.text}</span>
                    </Link>
                  </Dropdown.Item>
                );
              })}

              {/* 分隔线--LLM Hub */}
              <Dropdown.Divider className='!my-1.5 !bg-semi-color-border dark:!bg-gray-600' />

              {/* 语言选择子菜单--LLM Hub */}
              <Dropdown
                position='leftTop'
                trigger='click'
                showTick
                render={
                  <Dropdown.Menu className='!bg-semi-color-bg-overlay !border-semi-color-border !shadow-lg !rounded-xl dark:!bg-gray-700 dark:!border-gray-600 !min-w-[130px] !py-1'>
                    {languages.map(({ code, name, Flag }) => (
                      <Dropdown.Item
                        key={code}
                        onClick={() => handleLanguageSelect(code)}
                        className={`!flex !items-center !gap-2.5 !px-3 !py-2 !text-sm !text-semi-color-text-0 dark:!text-gray-200 !rounded-lg !mx-1 ${
                          currentLang === code
                            ? '!bg-semi-color-primary-light-default dark:!bg-blue-600 !font-semibold'
                            : 'hover:!bg-semi-color-fill-1 dark:hover:!bg-gray-600'
                        }`}
                      >
                        <Flag title={name} className='!w-5 !h-auto' />
                        <span>{name}</span>
                      </Dropdown.Item>
                    ))}
                  </Dropdown.Menu>
                }
              >
                <Dropdown.Item className='!px-4 !py-2.5 !text-sm !text-semi-color-text-0 hover:!bg-semi-color-fill-1 dark:!text-gray-200 dark:hover:!bg-blue-500 dark:hover:!text-white !rounded-lg !mx-1'>
                  <div className='flex items-center justify-between w-full'>
                    <div className='flex items-center gap-2'>
                      <Languages size={16} className='text-semi-color-text-2' />
                      <span className='font-medium'>{t('语言')}</span>
                    </div>
                    <ChevronRight size={14} className='text-semi-color-text-2' />
                  </div>
                </Dropdown.Item>
              </Dropdown>
            </Dropdown.Menu>
          }
        >
          <Button
            icon={<Menu size={18} />}
            aria-label={t('导航菜单')}
            theme='borderless'
            type='tertiary'
            className='!p-1.5 !text-current focus:!bg-semi-color-fill-1 dark:focus:!bg-gray-700 !rounded-full !bg-semi-color-fill-0 dark:!bg-semi-color-fill-1 hover:!bg-semi-color-fill-1 dark:hover:!bg-semi-color-fill-2'
          />
        </Dropdown>
    );
  };

  // 移动端显示下拉菜单，桌面端显示水平导航--LLM Hub
  if (isMobile) {
    return (
      <nav className='flex items-center'>
        <SkeletonWrapper
          loading={isLoading}
          type='navigation'
          count={1}
          width={36}
          height={36}
          isMobile={isMobile}
        >
          {renderMobileDropdown()}
        </SkeletonWrapper>
      </nav>
    );
  }

  return (
    <nav className='flex items-center gap-1 lg:gap-2 overflow-x-auto whitespace-nowrap scrollbar-hide'>
      <SkeletonWrapper
        loading={isLoading}
        type='navigation'
        count={4}
        width={60}
        height={16}
        isMobile={isMobile}
      >
        {renderDesktopNavLinks()}
      </SkeletonWrapper>
    </nav>
  );
};

export default Navigation;
