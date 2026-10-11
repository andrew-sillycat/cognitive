/**
 * Error Message Translation Resources - English (US)
 * Shallow nesting - HTTP error codes grouped, others flat
 */

export default {
  // ==================== HTTP Error Codes ====================
  http: {
    400: 'Bad Request',
    401: 'Unauthorized, please sign in',
    403: 'Forbidden, permission denied',
    404: 'Resource not found',
    405: 'Method not allowed',
    408: 'Request timeout',
    409: 'Resource conflict',
    410: 'Resource has been deleted',
    413: 'Request entity too large',
    414: 'URI too long',
    415: 'Unsupported media type',
    429: 'Too many requests, please try again later',
    500: 'Internal server error',
    501: 'Not implemented',
    502: 'Bad gateway',
    503: 'Service unavailable',
    504: 'Gateway timeout'
  },

  // ==================== Form Validation Errors ====================
  form: {
    'Field is required': 'This field is required',
    'Invalid email': 'Invalid email address',
    'Invalid phone': 'Invalid phone number',
    'Invalid URL': 'Invalid URL',
    'Invalid input': 'Invalid input',
    'Must be a number': 'Must be a number',
    'Must be an integer': 'Must be an integer',
    'Password too short': 'Password must be at least 6 characters',
    'Password too long': 'Password must not exceed 20 characters',
    'Value too small': 'Value is too small',
    'Value too large': 'Value is too large',
    'Length too short': 'Length is too short',
    'Length too long': 'Length is too long'
  },

  // ==================== System Errors ====================
  'Page not found': 'Page not found',
  'Maintenance mode': 'System is under maintenance, please visit later',
  'Connection lost': 'Connection lost',
  'Storage quota exceeded': 'Storage quota exceeded',
  'Unsupported browser': 'Unsupported browser, please upgrade'
}
