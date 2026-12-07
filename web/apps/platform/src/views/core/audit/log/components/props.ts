import { State } from '../model';

export const basicProps = {
  state: {
    type: State,
    default: null,
  },
  column: {
    type: String,
    default: '',
  },
};
