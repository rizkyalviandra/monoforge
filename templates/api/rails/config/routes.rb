Rails.application.routes.draw do
  get "healthz", to: "health#show"

  # Everything else is a problem+json 404, or 405 for a known path (ErrorsController).
  match "*path", to: "errors#not_found", via: :all
end
