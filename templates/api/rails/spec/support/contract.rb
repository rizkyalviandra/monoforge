require "json_schemer"
require "yaml"

# Checks responses against packages/contracts/openapi.yaml, so the API cannot
# drift from the contract unnoticed. In request specs:
#
#   expect(response).to match_contract
#
# A response fails when its status or content type is not documented, or its
# body does not match the schema. Routes the contract does not define must
# answer with the Problem schema as application/problem+json.
module Contract
  SPEC_PATH = "packages/contracts/openapi.yaml".freeze
  PROBLEM = { "$ref" => "#/components/schemas/Problem" }.freeze

  class Undocumented < StandardError; end

  module_function

  def spec
    @spec ||= YAML.safe_load_file(find_up(SPEC_PATH))
  end

  def find_up(rel)
    dir = Pathname.pwd
    loop do
      candidate = dir.join(rel)
      return candidate if candidate.exist?
      raise "#{rel} not found above #{Pathname.pwd}" if dir.root?

      dir = dir.parent
    end
  end

  # Returns the problems found; empty when the response matches.
  def errors_for(method, path, status, media_type, body)
    validate(response_schema(method.downcase, path, status, media_type), body)
  rescue Undocumented => e
    [e.message]
  end

  # OpenAPI 3.1 schemas are JSON Schema 2020-12; components.schemas become $defs.
  def validate(schema, body)
    root = schema.merge(
      "$schema" => "https://json-schema.org/draft/2020-12/schema",
      "$defs" => spec.dig("components", "schemas")
    )
    root = JSON.parse(JSON.generate(root).gsub("#/components/schemas/", "#/$defs/"))
    JSONSchemer.schema(root).validate(JSON.parse(body)).map do |error|
      "- at '#{error['data_pointer']}': #{error['error']}"
    end
  end

  def response_schema(method, path, status, media_type)
    operation = operation(method, path)
    if operation.nil?
      return PROBLEM if media_type == "application/problem+json"

      raise Undocumented, "route is not in the contract, so it must answer application/problem+json"
    end

    response_for(operation, status).dig("content", media_type, "schema") ||
      raise(Undocumented, "content type #{media_type.inspect} is not documented for status #{status}")
  end

  def response_for(operation, status)
    responses = operation.fetch("responses", {})
    code = status.to_s
    responses[code] || responses[status] || responses["#{code[0]}XX"] || responses["default"] ||
      raise(Undocumented, "status #{code} is not documented")
  end

  # Matches a concrete path such as /notes/42 to a template such as /notes/{id}.
  def operation(method, path)
    spec.fetch("paths", {}).each do |template, item|
      return item[method] if matches?(template, path)
    end
    nil
  end

  def matches?(template, path)
    want = template.delete_prefix("/").delete_suffix("/").split("/", -1)
    got = path.delete_prefix("/").delete_suffix("/").split("/", -1)
    want.size == got.size && want.zip(got).all? { |w, g| w.start_with?("{") || w == g }
  end
end

RSpec::Matchers.define :match_contract do
  match do |response|
    @errors = Contract.errors_for(
      response.request.request_method, response.request.path,
      response.status, response.media_type, response.body
    )
    @errors.empty?
  end

  failure_message do |response|
    request = response.request
    "contract: #{request.request_method} #{request.path} -> #{response.status} #{response.media_type}:\n" \
      "#{@errors.join("\n")}"
  end
end
