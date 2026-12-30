// thumbSrc devolve a URL da capa. Capa sem endereço completo é de conector que
// não existe mais (montagem antiga): fica sem imagem.
export function thumbSrc(url: string): string {
  return url.startsWith('http') ? url : ''
}
