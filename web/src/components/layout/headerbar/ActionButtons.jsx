import React from 'react';
// import NewYearButton from './NewYearButton';
import NotificationButton from './NotificationButton';
// import ThemeToggle from './ThemeToggle';
import LanguageSelector from './LanguageSelector';
import UserArea from './UserArea';

const ActionButtons = ({
  // isNewYear,
  unreadCount,
  onNoticeOpen,
  // theme,
  // onThemeToggle,
  currentLang,
  onLanguageChange,
  userState,
  isLoading,
  isMobile,
  isSelfUseMode,
  logout,
  navigate,
  t,
}) => {
  return (
    <div className='flex items-center gap-1 md:gap-2'>
      {/* <NewYearButton isNewYear={isNewYear} /> */}

      <NotificationButton
        unreadCount={unreadCount}
        onNoticeOpen={onNoticeOpen}
        t={t}
      />

      {/*隐藏主题切换按钮--LLM Hub*/}
      {/*<ThemeToggle theme={theme} onThemeToggle={onThemeToggle} t={t} />*/}

      {/* 在移动端隐藏语言选择器--LLM Hub */}
      <div className='hidden md:block'>
        <LanguageSelector
          currentLang={currentLang}
          onLanguageChange={onLanguageChange}
          t={t}
        />
      </div>

      <UserArea
        userState={userState}
        isLoading={isLoading}
        isMobile={isMobile}
        isSelfUseMode={isSelfUseMode}
        logout={logout}
        navigate={navigate}
        t={t}
      />
    </div>
  );
};

export default ActionButtons;
