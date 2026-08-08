export const reducer = (state, action) => {
  switch (action.type) {
    case 'login':
      // v2 AuthFlow 重构后，login/register/oauth 等认证接口返回的 data 结构为
      // { access_token, session, user: { id, username, ... } }
      // 而 /api/user/self 等接口仍返回扁平结构 { id, username, ... }
      // 统一处理：如果 payload.user 存在（新格式）就用 payload.user，否则直接用 payload
      return {
        ...state,
        user: action.payload?.user ?? action.payload,
      };
    case 'logout':
      return {
        ...state,
        user: undefined,
      };

    default:
      return state;
  }
};

export const initialState = {
  user: undefined,
};
