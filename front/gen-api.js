const fs = require('fs');
const path = require('path');
const protobuf = require('protobufjs');

const protoDir = '../proto/application/api/v3'; // Directory containing proto files
const apiType = '(google.api.http)'

const commonTypeNames = (() => {
  const fileContent = fs.readFileSync(path.resolve(__dirname, protoDir, 'common.proto'), 'utf-8');
  const parsed = protobuf.parse(
    fileContent.split('\n').filter(line => !line.trim().startsWith('import')).join('\n'),
    { alternateCommentMode: true, keepCase: true },
  );
  const names = new Set();
  parsed.root.nestedArray.forEach((namespace) => {
    namespace.nestedArray.forEach((type) => {
      if (type instanceof protobuf.Type) {
        names.add(type.name);
      }
    });
  });
  return names;
})();

// Function to parse proto files and generate output
async function generateFiles() {
  const protoFiles = fs.readdirSync(path.resolve(__dirname, protoDir)).filter(file => file.endsWith('.proto'));

  for (const file of protoFiles) {
    const filePath = path.join(protoDir, file);
    // Read the file content and remove import statements
    let fileContent = fs.readFileSync(filePath, 'utf-8');
    fileContent = fileContent.split('\n').filter(line => !line.trim().startsWith('import'))
      .join('\n');

    const { root } = protobuf.parse(fileContent, { alternateCommentMode: true, keepCase: true });

    if (!root || !root.nestedArray || root.nestedArray.length === 0) {
      console.warn(`No data found in proto file: ${file}`);
      continue;
    }

    const fileName = path.basename(file, '.proto');

    // Generate TypeScript definitions
    const typeDefinitions = generateTypeDefinitions(root, fileName);
    const typeFileName = path.join('./src/@types', `${fileName}.d.ts`);
    fs.writeFileSync(typeFileName, typeDefinitions);

    // Generate API interface definitions
    const apiDefinitions = generateApiDefinitions(root, fileName);
    const apiFileName = path.join('./src/api/modules', `${fileName}.ts`);
    fs.writeFileSync(apiFileName, apiDefinitions);
  }
}

function appendInterfaceToTypeDefinitions(type, fileName, prefix = '') {
  if (!(type instanceof protobuf.Type)) return '';
  let output = '';
  const typeCommentList = type.comment?.split('\n');
  output += typeCommentList?.length ? `${typeCommentList.map(comment => `// ${comment}\n`).join('')}` : '';
  output += `${fileName === 'common' ? '' : 'export '}interface ${prefix}${type.name} {\n`;
  type.fieldsArray.forEach((field) => {
    const commentList = field.comment?.split('\n');
    output += commentList?.length ? `${commentList.map(comment => `  // ${comment}\n`).join('')}` : '';
    // 当前类型是否在当前fields中定义，如果定义了则重新命名，防止名称冲突
    const fieldTypeName = mapProtoTypeToTs(field);
    const isCurrentTypeInFields = type.nestedArray.find(t => t.name === field.type);
    const fieldType = isCurrentTypeInFields ? `${type.name}${fieldTypeName}` : fieldTypeName;
    // protobufjs represents a proto3 optional field as a synthetic oneof named `_${field}`.
    const isProto3Optional = field.partOf?.name === `_${field.name}`;
    output += `  ${field.name}${isProto3Optional ? '?' : ''}: ${fieldType};\n`;
  });
  output += '}\n\n';
  // 兼容里面的message
  type.nestedArray.forEach((nestedType) => {
    output += appendInterfaceToTypeDefinitions(nestedType, fileName, type.name);
  });
  return output;
}
// Function to generate TypeScript type definitions
function generateTypeDefinitions(root, fileName) {
  let output = '// gen-api.js 自动生成，请勿手动修改\n';
  root.nestedArray.forEach((namespace) => {
    namespace.nestedArray.forEach((type) => {
      output += appendInterfaceToTypeDefinitions(type, fileName);
    });
  });
  return output;
}

const allHttpMethods = ['get', 'post', 'put', 'delete', 'patch'];

// Function to generate API interface definitions
function generateApiDefinitions(root, fileName) {
  let output = `// gen-api.js 自动生成，请勿手动修改
import { type Config } from '../interceptors';

`;

  let tmpOutput = '';
  const types = [];
  root.nestedArray.forEach((namespace) => {
    namespace.nestedArray.forEach((service) => {
      if (service instanceof protobuf.Service) {
        tmpOutput += `export const ${service.name}Service = {\n`;
        service.methodsArray.forEach((method) => {
          const trpcOpts = method.parsedOptions?.find(opt => opt[apiType]);
          let httpMethod = '';
          let path = '';
          if (trpcOpts) {
            httpMethod = allHttpMethods.find(m => trpcOpts[apiType]?.[m]);
            path = trpcOpts[apiType]?.[httpMethod];
          }
          const requestType = method.requestType.split('.').pop();
          addApiType(requestType, fileName, types);
          addApiType(method.responseType, fileName, types);
          const responseData = commonTypeNames.has(method.responseType)
            ? method.responseType
            : `${method.responseType}['data']`;
          const commentList = method.comment?.split('\n');
          tmpOutput += commentList?.length ? `${commentList.map(comment => `  // ${comment}`.trimEnd() + '\n').join('')}` : '';
          tmpOutput += `  ${method.name}: async <Request = ${requestType}, ResponseData = ${responseData}>(params?: Request, config?: Config) => await fetch.${httpMethod}<Request, ResponseData>('${path}')(params, config),\n`;
        });
        tmpOutput += '};\n\n';
      }
    });
  });

  const sortedTypes = [...types].sort((left, right) => (left.toLowerCase() < right.toLowerCase() ? -1 : 1));
  output += `import type { ${sortedTypes.join(', ')} } from '@/@types/${fileName}';\n`;

  output += `import Fetch from '@/api/fetch';

const fetch = new Fetch({
  prefix: \`\${import.meta.env.BK_API_PREFIX}\`,
});\n\n`;

  output += tmpOutput;

  return output;
}

function addApiType(typeName, fileName, types) {
  if (fileName !== 'common' && commonTypeNames.has(typeName)) {
    return;
  }
  if (!types.includes(typeName)) {
    types.push(typeName);
  }
}

// Helper function to map proto types to TypeScript types
function mapProtoTypeToTs(field) {
  if (field.map) {
    return `Record<${field.keyType}, ${mapBasicProtoTypeToTs(field.type)}>`;
  }
  if (field.repeated) {
    return `${mapBasicProtoTypeToTs(field.type)}[]`;
  }
  const { type } = field;
  return mapBasicProtoTypeToTs(type);
}

function mapBasicProtoTypeToTs(type) {
  switch (type) {
    case 'string':
      return 'string';
    case 'int32':
    case 'int64':
    case 'uint32':
    case 'uint64':
    case 'float':
    case 'double':
      return 'number';
    case 'bool':
      return 'boolean';
    case 'google.protobuf.Struct':
      return 'Record<string, any>';
    case 'google.protobuf.Timestamp':
      return 'Date';
    default:
      return type; // For complex types, return as is
  }
}

generateFiles().catch(console.error);
