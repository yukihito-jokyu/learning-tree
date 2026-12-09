// Vite の ?raw の読み込み（ファイルの中身を文字列にする）の型。vite/client の型は relay から読めないので、ここで宣言する
declare module "*?raw" {
  const content: string;
  export default content;
}
