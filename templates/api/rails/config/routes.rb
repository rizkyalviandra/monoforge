Rails.application.routes.draw do
  get "healthz", to: "health#show"

  # Everything else is a problem+json 404 (the contract's default response).
  match "*path", to: "errors#not_found", via: :all
end
